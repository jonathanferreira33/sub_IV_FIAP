package application_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

type RoundTripMock struct {
	RoundTripFunc func(req *http.Request) *http.Response
}

func (m *RoundTripMock) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.RoundTripFunc(req), nil
}

func TestInitiateSale_Success(t *testing.T) {
	mockClient := &http.Client{
		Transport: &RoundTripMock{
			RoundTripFunc: func(req *http.Request) *http.Response {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(`{}`)),
				}
			},
		},
	}
}
