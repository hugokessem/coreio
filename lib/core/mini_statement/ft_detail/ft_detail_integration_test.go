package ftdetail

import (
	"crypto/tls"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const ftDetailEndpoint = "https://devapisuperapp.cbe.com.et/superapp/parser/proxy/CBESUPERAPP/services?target=http%3A%2F%2F10.1.15.195%3A8080&wsdl=null"

func TestIntegrationFTDetail(t *testing.T) {
	params := Params{
		Username:    "SUPERAPP",
		Password:    "123456",
		FTReference: "FT2134303C9Y",
	}

	xmlRequest := NewFTDetail(params)
	t.Logf("xmlRequest: %s", xmlRequest)
	require.NotEmpty(t, xmlRequest)

	req, err := http.NewRequest(http.MethodPost, ftDetailEndpoint, strings.NewReader(xmlRequest))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
		},
		Timeout: 60 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Logf("Network error (endpoint may be unreachable): %v", err)
		t.Skip("Skipping test due to network error - endpoint may be unreachable")
		return
	}
	require.NotNil(t, resp)
	defer resp.Body.Close()

	t.Logf("Response status: %s", resp.Status)

	responseData, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NotEmpty(t, responseData)
	t.Logf("Raw response: %s", string(responseData))

	result, err := ParseFTDetailSOAP(string(responseData))
	require.NoError(t, err)
	require.NotNil(t, result)

	t.Logf("Result Success: %v", result.Success)
	if len(result.Messages) > 0 {
		t.Logf("Messages: %v", result.Messages)
	}

	if result.Success {
		require.NotEmpty(t, result.Details)
		assert.NotEmpty(t, result.Details[0])
		t.Logf("FT detail: %v", result.Details[0])
		return
	}

	require.NotEmpty(t, result.Messages, "failed FT detail lookup should return messages")
}
