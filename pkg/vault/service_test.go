/*
 *
 *
 * MIT NON-AI License
 *
 * Copyright (c) 2022-2025 Aleksei Kotelnikov(gudron2s@gmail.com)
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy of the software and associated documentation files (the "Software"),
 * to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense,
 * and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
 *
 * In addition, the following restrictions apply:
 *
 * 1. The Software and any modifications made to it may not be used for the purpose of training or improving machine learning algorithms,
 * including but not limited to artificial intelligence, natural language processing, or data mining. This condition applies to any derivatives,
 * modifications, or updates based on the Software code. Any usage of the Software in an AI-training dataset is considered a breach of this License.
 *
 * 2. The Software may not be included in any dataset used for training or improving machine learning algorithms,
 * including but not limited to artificial intelligence, natural language processing, or data mining.
 *
 * 3. Any person or organization found to be in violation of these restrictions will be subject to legal action and may be held liable
 * for any damages resulting from such use.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
 * DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
 * OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
 *
 */

package vault

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	vaultApi "github.com/hashicorp/vault/api"
)

var (
	_ loggerFabricService   = (*stubLoggerFabric)(nil)
	_ loggerHelperService   = (*stubLoggerHelper)(nil)
	_ errorFormatterService = (*stubErrorFormatter)(nil)
	_ configService         = (*stubConfig)(nil)
	_ clientService         = (*stubClient)(nil)
)

const errorFieldKey = "error"

type testCodedError struct {
	err     error
	message string
	code    int
}

func (e *testCodedError) Error() string {
	return e.message
}

func (e *testCodedError) Unwrap() error {
	return e.err
}

type stubErrorFormatter struct {
	errorOnlyCalls int
}

func (s *stubErrorFormatter) ErrWithCode(err error, code int) error {
	if err == nil {
		return nil
	}

	return &testCodedError{
		code:    code,
		message: fmt.Sprintf("%s (code %d)", err.Error(), code),
		err:     err,
	}
}

func (s *stubErrorFormatter) NewErrorWithCode(text string, code int) error {
	return &testCodedError{
		code:    code,
		message: text,
	}
}

func (s *stubErrorFormatter) ErrorGetCode(err error) int {
	return s.ErrGetCode(err)
}

func (s *stubErrorFormatter) ErrGetCode(err error) int {
	var codedErr *testCodedError
	if errors.As(err, &codedErr) {
		return codedErr.code
	}

	return 0
}

func (s *stubErrorFormatter) ErrorCodeIsOneOf(err error, codes ...int) (int, bool) {
	return s.ErrCodeIsOneOf(err, codes...)
}

func (s *stubErrorFormatter) ErrCodeIsOneOf(err error, codes ...int) (int, bool) {
	code := s.ErrGetCode(err)
	for _, candidate := range codes {
		if code != 0 && candidate == code {
			return code, true
		}
	}

	return 0, false
}

func (s *stubErrorFormatter) ErrorNoWrap(err error) error {
	return err
}

func (s *stubErrorFormatter) ErrNoWrap(err error) error {
	return s.ErrorNoWrap(err)
}

func (s *stubErrorFormatter) ErrorOnly(err error, details ...string) error {
	if err == nil {
		return nil
	}

	s.errorOnlyCalls++

	if len(details) == 0 {
		return fmt.Errorf("[stub_scope]: %w", err)
	}

	return fmt.Errorf("[stub_scope]: %w -> %s", err, strings.Join(details, ", "))
}

func (s *stubErrorFormatter) Error(err error, details ...string) error {
	return s.ErrorOnly(err, details...)
}

func (s *stubErrorFormatter) Errorf(err error, format string, args ...interface{}) error {
	return s.ErrorOnly(err, fmt.Sprintf(format, args...))
}

func (s *stubErrorFormatter) NewError(details ...string) error {
	return fmt.Errorf("[stub_scope]: %s", strings.Join(details, ", "))
}

func (s *stubErrorFormatter) NewErrorf(format string, args ...interface{}) error {
	return s.NewError(fmt.Sprintf(format, args...))
}

type stubLoggerFabric struct {
	handler slog.Handler
}

func (f *stubLoggerFabric) NewSlogLoggerEntry(fields ...any) *slog.Logger {
	return f.newLogger(fields...)
}

func (f *stubLoggerFabric) NewSlogNamedLoggerEntry(named string, fields ...any) *slog.Logger {
	return f.newLogger(append([]any{slog.String("component", named)}, fields...)...)
}

func (f *stubLoggerFabric) NewSlogLoggerEntryWithFields(fields ...slog.Attr) *slog.Logger {
	args := make([]any, 0, len(fields))
	for _, field := range fields {
		args = append(args, field)
	}

	return f.newLogger(args...)
}

func (f *stubLoggerFabric) newLogger(fields ...any) *slog.Logger {
	handler := f.handler
	if handler == nil {
		handler = slog.DiscardHandler
	}

	return slog.New(handler).With(fields...)
}

type stubLoggerHelper struct {
	calls int
}

func (h *stubLoggerHelper) ErrorAttr(err error) slog.Attr {
	h.calls++

	if err == nil {
		return slog.String(errorFieldKey, "")
	}

	return slog.Any(errorFieldKey, err)
}

type stubConfig struct {
	tokenRenewTTL int
}

func (c *stubConfig) GetAddress() string {
	return ""
}

func (c *stubConfig) GetHost() string {
	return ""
}

func (c *stubConfig) GetPort() uint32 {
	return 0
}

func (c *stubConfig) IsUseHTTPS() bool {
	return false
}

func (c *stubConfig) GetAuthMethod() string {
	return ""
}

func (c *stubConfig) GetDataPath() string {
	return ""
}

func (c *stubConfig) GetTokenRenewTTL() int {
	return c.tokenRenewTTL
}

func (c *stubConfig) GetApplicationStageName() string {
	return ""
}

func (c *stubConfig) GetApplicationEnvironment() string {
	return ""
}

type stubClient struct {
	authMethod string
}

func (c *stubClient) GetAuthMethod() string {
	return c.authMethod
}

func (c *stubClient) GetClient() *vaultApi.Client {
	return nil
}

func (c *stubClient) Login(_ context.Context) (*vaultApi.Client, error) {
	return nil, fmt.Errorf("stub login is not implemented")
}

func assertErrorAttr(t *testing.T, attr slog.Attr, wantErr error) {
	t.Helper()

	if attr.Key != errorFieldKey {
		t.Fatalf("unexpected attr key: %q", attr.Key)
	}

	if wantErr == nil {
		if attr.Value.Kind() != slog.KindString {
			t.Fatalf("expected string attr value for nil error, got: %v", attr.Value.Kind())
		}

		if attr.Value.String() != "" {
			t.Errorf("expected empty attr value for nil error, got: %q", attr.Value.String())
		}

		return
	}

	if attr.Value.Kind() != slog.KindAny {
		t.Fatalf("expected any attr value for non-nil error, got: %v", attr.Value.Kind())
	}

	attrErr, ok := attr.Value.Any().(error)
	if !ok {
		t.Fatalf("expected error type in attr, got: %T", attr.Value.Any())
	}

	if !errors.Is(attrErr, wantErr) {
		t.Errorf("expected attr error to wrap %v, got %v", wantErr, attrErr)
	}

	if attrErr.Error() != wantErr.Error() {
		t.Errorf("unexpected attr error message: %q", attrErr.Error())
	}
}

func TestNewServiceStoresInjectedLoggerHelper(t *testing.T) {
	t.Parallel()

	baseErr := errors.New("vault unavailable")

	logBuilder := &stubLoggerFabric{handler: slog.DiscardHandler}
	errFmtSvc := &stubErrorFormatter{}
	helper := &stubLoggerHelper{}
	cfg := &stubConfig{tokenRenewTTL: 60}
	client := &stubClient{authMethod: "token"}

	svc, err := NewService(logBuilder, errFmtSvc, cfg, client, helper)
	if err != nil {
		t.Fatalf("unexpected error from NewService: %v", err)
	}

	if svc.lh == nil {
		t.Fatal("expected non-nil logger helper")
	}

	if svc.lh != helper {
		t.Fatalf("expected injected helper to be stored directly, got: %T", svc.lh)
	}

	assertErrorAttr(t, svc.lh.ErrorAttr(nil), nil)
	assertErrorAttr(t, svc.lh.ErrorAttr(baseErr), baseErr)

	if helper.calls != 2 {
		t.Errorf("unexpected helper calls: %d, expected: 2", helper.calls)
	}

	if errFmtSvc.errorOnlyCalls != 0 {
		t.Errorf("expected formatter not to be called, got %d calls", errFmtSvc.errorOnlyCalls)
	}
}

func TestNewRenewerStoresInjectedLoggerHelper(t *testing.T) {
	t.Parallel()

	baseErr := errors.New("renew failed")

	logger := slog.New(slog.DiscardHandler)
	errFmtSvc := &stubErrorFormatter{}
	helper := &stubLoggerHelper{}
	client := &stubClient{authMethod: "token"}

	renewSvc := newRenewer(logger, errFmtSvc, client, 120, helper)

	if renewSvc.lh == nil {
		t.Fatal("expected non-nil logger helper")
	}

	if renewSvc.lh != helper {
		t.Fatalf("expected injected helper to be stored directly, got: %T", renewSvc.lh)
	}

	assertErrorAttr(t, renewSvc.lh.ErrorAttr(nil), nil)
	assertErrorAttr(t, renewSvc.lh.ErrorAttr(baseErr), baseErr)

	if helper.calls != 2 {
		t.Errorf("unexpected helper calls: %d, expected: 2", helper.calls)
	}
}
