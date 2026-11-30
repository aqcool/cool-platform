package condition

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/aqcool/cool-platform/app/gateway/config"
)

var nopBody = io.NopCloser(&bytes.Buffer{})

func TestRetryByStatusCode(t *testing.T) {
	testCases := []struct {
		cond   *byStatusCode
		resp   *http.Response
		result bool
	}{
		{
			cond: &byStatusCode{
				code: "501",
			},
			resp:   &http.Response{StatusCode: 501, Body: nopBody},
			result: true,
		},
		{
			cond: &byStatusCode{
				code: "501-509",
			},
			resp:   &http.Response{StatusCode: 500, Body: nopBody},
			result: false,
		},
		{
			cond: &byStatusCode{
				code: "501-509",
			},
			resp:   &http.Response{StatusCode: 502, Body: nopBody},
			result: true,
		},
	}

	for _, testCase := range testCases {
		if err := testCase.cond.Prepare(); err != nil {
			t.Errorf("prepare error: %v", err)
		}
		result := testCase.cond.Judge(testCase.resp)
		if result != testCase.result {
			t.Errorf("%v, %d: expected %v, got %v", testCase.cond.code, testCase.resp.StatusCode, testCase.result, result)
		}
	}
}

func TestRetryByHeader(t *testing.T) {
	testCases := []struct {
		cond   *byHeader
		resp   *http.Response
		result bool
	}{
		{
			cond: &byHeader{
				name:  "Grpc-Status",
				value: "5",
			},
			resp: &http.Response{
				Header: http.Header{
					"Grpc-Status": []string{"5"},
				},
				Body: nopBody,
			},
			result: true,
		},
		{
			cond: &byHeader{
				name:  "Grpc-Status",
				value: `["5", "15"]`,
			},
			resp: &http.Response{
				Header: http.Header{
					"Grpc-Status": []string{"10"},
				},
				Body: nopBody,
			},
			result: false,
		},
		{
			cond: &byHeader{
				name:  "Grpc-Status",
				value: `["5","15"]`,
			},
			resp: &http.Response{
				Header: http.Header{
					"Grpc-Status": []string{"15"},
				},
				Body: nopBody,
			},
			result: true,
		},
		{
			cond: &byHeader{
				name:  "Grpc-Status",
				value: `16`,
			},
			resp: &http.Response{
				Header: http.Header{
					"Grpc-Status": []string{"16"},
				},
				Body: nopBody,
			},
			result: true,
		},
		{
			cond: &byHeader{
				name:  "xxx-should-retry",
				value: "true",
			},
			resp: &http.Response{
				Header: http.Header{
					"Xxx-Should-Retry": []string{"true"},
				},
				Body: nopBody,
			},
			result: true,
		},
		{
			cond: &byHeader{
				name:  "xxx-should-retry",
				value: "true",
			},
			resp: &http.Response{
				Header: http.Header{},
				Body:   nopBody,
			},
			result: false,
		},
	}
	for _, testCase := range testCases {
		if err := testCase.cond.Prepare(); err != nil {
			t.Errorf("prepare error: %v", err)
		}
		result := testCase.cond.Judge(testCase.resp)
		if result != testCase.result {
			t.Errorf("%v, %v: expected %v, got %v", testCase.cond.name, testCase.resp.Header, testCase.result, result)
		}
	}
}

func TestParseCondition(t *testing.T) {
	conditions, err := ParseConditon(
		config.Condition{ByStatusCode: "502-504"},
		config.Condition{ByHeader: &config.HeaderCondition{Name: "Grpc-Status", Value: "14"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(conditions) != 2 {
		t.Errorf("expected 2 conditions, got %d", len(conditions))
	}
}
