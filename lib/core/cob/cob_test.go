package cob

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCheckCOBStatus(t *testing.T) {
	xmlRequest := NewCheckCOBStatus(Params{
		Username: "SUPERAPP",
		Password: "123456",
		Company:  "ET0011859",
	})

	assert.Contains(t, xmlRequest, "<cbes:CheckCOBstatusforSuperApp>")
	assert.Contains(t, xmlRequest, "<company>ET0011859</company>")
	assert.Contains(t, xmlRequest, "<password>123456</password>")
	assert.Contains(t, xmlRequest, "<userName>SUPERAPP</userName>")
	assert.Contains(t, xmlRequest, "<columnName>@ID</columnName>")
	assert.Contains(t, xmlRequest, "<criteriaValue>ET0011859</criteriaValue>")
	assert.Contains(t, xmlRequest, "<operand>EQ</operand>")
}

func TestParseCheckCOBStatusSOAP_Success(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns63:CheckCOBstatusforSuperAppResponse xmlns:ns63="http://temenos.com/CBESUPERAPP" xmlns:ns49="http://temenos.com/COBSTATUSSUPERAPP">
<Status>
<successIndicator>Success</successIndicator>
</Status>
<COBSTATUSSUPERAPPType>
<ns49:gCOBSTATUSSUPERAPPDetailType>
<ns49:mCOBSTATUSSUPERAPPDetailType>
<ns49:COBStatus>O</ns49:COBStatus>
</ns49:mCOBSTATUSSUPERAPPDetailType>
</ns49:gCOBSTATUSSUPERAPPDetailType>
</COBSTATUSSUPERAPPType>
</ns63:CheckCOBstatusforSuperAppResponse>
</S:Body>
</S:Envelope>`

	result, err := ParseCheckCOBStatusSOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	require.NotNil(t, result.Detail)
	assert.Equal(t, "O", result.Detail.COBStatus)
}

func TestParseCheckCOBStatusSOAP_Failure(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns63:CheckCOBstatusforSuperAppResponse xmlns:ns63="http://temenos.com/CBESUPERAPP">
<Status>
<successIndicator>T24Error</successIndicator>
<messages>No records were found that matched the selection criteria</messages>
</Status>
</ns63:CheckCOBstatusforSuperAppResponse>
</S:Body>
</S:Envelope>`

	result, err := ParseCheckCOBStatusSOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Nil(t, result.Detail)
	assert.Equal(t, []string{"No records were found that matched the selection criteria"}, result.Messages)
}

func TestParseCheckCOBStatusSOAP_MissingStatus(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns63:CheckCOBstatusforSuperAppResponse xmlns:ns63="http://temenos.com/CBESUPERAPP"/>
</S:Body>
</S:Envelope>`

	result, err := ParseCheckCOBStatusSOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Missing Status"}, result.Messages)
}

func TestParseCheckCOBStatusSOAP_InvalidResponseType(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<SomeOtherResponse/>
</S:Body>
</S:Envelope>`

	result, err := ParseCheckCOBStatusSOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Invalid response type"}, result.Messages)
}

func TestParseCheckCOBStatusSOAP_InvalidXML(t *testing.T) {
	result, err := ParseCheckCOBStatusSOAP(`<not-xml`)
	require.Error(t, err)
	assert.Nil(t, result)
}
