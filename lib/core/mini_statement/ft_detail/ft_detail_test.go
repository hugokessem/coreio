package ftdetail

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFTDetail(t *testing.T) {
	xmlRequest := NewFTDetail(Params{
		Username:    "SUPERAPP",
		Password:    "123456",
		FTReference: "FT2134303C9Y",
	})

	assert.Contains(t, xmlRequest, "<cbes:TransactionDetail>")
	assert.Contains(t, xmlRequest, "<company/>")
	assert.Contains(t, xmlRequest, "<password>123456</password>")
	assert.Contains(t, xmlRequest, "<userName>SUPERAPP</userName>")
	assert.Contains(t, xmlRequest, "<columnName>CBE.REF</columnName>")
	assert.Contains(t, xmlRequest, "<criteriaValue>FT2134303C9Y</criteriaValue>")
	assert.Contains(t, xmlRequest, "<operand>EQ</operand>")
}

func TestParseFTDetailSOAP_Success(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns9:TransactionDetailResponse xmlns:ns9="http://temenos.com/CBESUPERAPP" xmlns:ns8="http://temenos.com/GETFTDETAILSSUPERAPP">
<Status>
<successIndicator>Success</successIndicator>
</Status>
<GETFTDETAILSSUPERAPPType>
<ns8:gGETFTDETAILSSUPERAPPDetailType>
<ns8:mGETFTDETAILSSUPERAPPDetailType>
<ns8:CBEREF>FT2134303C9Y</ns8:CBEREF>
<ns8:DEBITACCTNO>1000259876854</ns8:DEBITACCTNO>
<ns8:DEBITAMOUNT>150.00</ns8:DEBITAMOUNT>
<ns8:gPAYMENTDETAILS>
<ns8:PAYMENTDETAILS>rent</ns8:PAYMENTDETAILS>
<ns8:PAYMENTDETAILS>march</ns8:PAYMENTDETAILS>
</ns8:gPAYMENTDETAILS>
</ns8:mGETFTDETAILSSUPERAPPDetailType>
</ns8:gGETFTDETAILSSUPERAPPDetailType>
</GETFTDETAILSSUPERAPPType>
</ns9:TransactionDetailResponse>
</S:Body>
</S:Envelope>`

	result, err := ParseFTDetailSOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	require.Len(t, result.Details, 1)
	assert.Equal(t, "FT2134303C9Y", result.Details[0]["CBEREF"])
	assert.Equal(t, "1000259876854", result.Details[0]["DEBITACCTNO"])
	assert.Equal(t, "150.00", result.Details[0]["DEBITAMOUNT"])
	assert.Equal(t, "rent\nmarch", result.Details[0]["PAYMENTDETAILS"])
}

func TestParseFTDetailSOAP_Failure(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns9:TransactionDetailResponse xmlns:ns9="http://temenos.com/CBESUPERAPP">
<Status>
<successIndicator>T24Error</successIndicator>
<messages>No records were found that matched the selection criteria</messages>
</Status>
</ns9:TransactionDetailResponse>
</S:Body>
</S:Envelope>`

	result, err := ParseFTDetailSOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Empty(t, result.Details)
	assert.Equal(t, []string{"No records were found that matched the selection criteria"}, result.Messages)
}

func TestParseFTDetailSOAP_NoDetail(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns9:TransactionDetailResponse xmlns:ns9="http://temenos.com/CBESUPERAPP">
<Status>
<successIndicator>Success</successIndicator>
</Status>
</ns9:TransactionDetailResponse>
</S:Body>
</S:Envelope>`

	result, err := ParseFTDetailSOAP(xmlData)
	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"No FT detail found"}, result.Messages)
}

func TestParseFTDetailSOAP_MissingStatus(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns9:TransactionDetailResponse xmlns:ns9="http://temenos.com/CBESUPERAPP"/>
</S:Body>
</S:Envelope>`

	result, err := ParseFTDetailSOAP(xmlData)
	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Missing Status"}, result.Messages)
}

func TestParseFTDetailSOAP_InvalidResponseType(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body><SomeOtherResponse/></S:Body>
</S:Envelope>`

	result, err := ParseFTDetailSOAP(xmlData)
	require.NoError(t, err)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Invalid response type"}, result.Messages)
}

func TestParseFTDetailSOAP_InvalidXML(t *testing.T) {
	result, err := ParseFTDetailSOAP(`<not-xml`)
	require.Error(t, err)
	assert.Nil(t, result)
}
