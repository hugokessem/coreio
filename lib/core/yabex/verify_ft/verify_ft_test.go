package verifyft

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewYabexFundTransferVerify(t *testing.T) {
	tests := []struct {
		name   string
		params Params
		expect []string
	}{
		{
			name: "generates validate request XML",
			params: Params{
				Username:            "SUPERAPP",
				Password:            "123456",
				DebitAccountNumber:  "1000263525144",
				DebitCurrency:       "ETB",
				DebitAmount:         "30.00",
				CreditAccountNumber: "1000517052152",
				MerchantServiceCode: "YABX",
				SourceChannel:       "APP",
				SuperappRole:        "CUSTOMER",
				ClientReference:     "client-ref-1",
				ServiceCode:         "YABEX",
				SuperappUserCode:    "SA1036559081:123456789",
			},
			expect: []string{
				"<soapenv:Envelope",
				"<cbes:YabexDisbursementSuperApp_Validate>",
				"<password>123456</password>",
				"<userName>SUPERAPP</userName>",
				"<fun:DEBITACCTNO>1000263525144</fun:DEBITACCTNO>",
				"<fun:DEBITCURRENCY>ETB</fun:DEBITCURRENCY>",
				"<fun:DEBITAMOUNT>30.00</fun:DEBITAMOUNT>",
				"<fun:CREDITACCTNO>1000517052152</fun:CREDITACCTNO>",
				"<fun:ORDERINGCUST>YABX</fun:ORDERINGCUST>",
				"<fun:ORDERINGCUST>APP</fun:ORDERINGCUST>",
				"<fun:ORDERINGCUST>CUSTOMER</fun:ORDERINGCUST>",
				"<fun:ClientReference>client-ref-1</fun:ClientReference>",
				"<fun:ServiceCode>YABEX</fun:ServiceCode>",
				"<fun:UserID>SA1036559081</fun:UserID>",
			},
		},
		{
			name: "uses full superapp user code when no colon",
			params: Params{
				Username:            "SUPERAPP",
				Password:            "123456",
				DebitAccountNumber:  "1000263525144",
				DebitCurrency:       "ETB",
				DebitAmount:         "10",
				CreditAccountNumber: "1000517052152",
				MerchantServiceCode: "YABX",
				SourceChannel:       "USSD",
				SuperappRole:        "AGENT",
				ClientReference:     "client-ref-2",
				ServiceCode:         "YABEX",
				SuperappUserCode:    "SA1036559081",
			},
			expect: []string{
				"<fun:UserID>SA1036559081</fun:UserID>",
				"<fun:ORDERINGCUST>YABX</fun:ORDERINGCUST>",
				"<fun:ORDERINGCUST>USSD</fun:ORDERINGCUST>",
				"<fun:ORDERINGCUST>AGENT</fun:ORDERINGCUST>",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			xmlRequest := NewYabexFundTransferVerify(tc.params)
			assert.NotEmpty(t, xmlRequest)
			for _, expected := range tc.expect {
				assert.Contains(t, xmlRequest, expected)
			}
		})
	}
}

func TestNewYabexFundTransferVerify_MissingRequiredFields(t *testing.T) {
	tests := []struct {
		name   string
		params Params
	}{
		{
			name: "missing debit currency",
			params: Params{
				Username:            "SUPERAPP",
				Password:            "123456",
				DebitAccountNumber:  "1000263525144",
				DebitAmount:         "30.00",
				CreditAccountNumber: "1000517052152",
			},
		},
		{
			name: "missing debit amount",
			params: Params{
				Username:            "SUPERAPP",
				Password:            "123456",
				DebitAccountNumber:  "1000263525144",
				DebitCurrency:       "ETB",
				CreditAccountNumber: "1000517052152",
			},
		},
		{
			name: "missing debit currency and amount",
			params: Params{
				Username:            "SUPERAPP",
				Password:            "123456",
				DebitAccountNumber:  "1000263525144",
				CreditAccountNumber: "1000517052152",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := NewYabexFundTransferVerify(tc.params)
			assert.Equal(t, "DebitCurrency and DebitAmount are Required!", result)
		})
	}
}

func TestParseYabexFundTransferVerifySOAP_Success(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <ns58:YabexDisbursementSuperApp_ValidateResponse xmlns:ns20="http://temenos.com/FUNDSTRANSFER" xmlns:ns58="http://temenos.com/CBESUPERAPP">
            <Status>
                <transactionId>FT21343YABX1</transactionId>
                <messageId></messageId>
                <successIndicator>Success</successIndicator>
                <application>FUNDS.TRANSFER</application>
            </Status>
            <FUNDSTRANSFERType id="FT21343YABX1">
                <ns20:TRANSACTIONTYPE>ACSA</ns20:TRANSACTIONTYPE>
                <ns20:DEBITACCTNO>1000263525144</ns20:DEBITACCTNO>
                <ns20:CURRENCYMKTDR>1</ns20:CURRENCYMKTDR>
                <ns20:DEBITCURRENCY>ETB</ns20:DEBITCURRENCY>
                <ns20:DEBITAMOUNT>30.00</ns20:DEBITAMOUNT>
                <ns20:DEBITVALUEDATE>20211209</ns20:DEBITVALUEDATE>
                <ns20:DEBITTHEIRREF>YABX DEBIT</ns20:DEBITTHEIRREF>
                <ns20:CREDITTHEIRREF>YABX CREDIT</ns20:CREDITTHEIRREF>
                <ns20:CREDITACCTNO>1000517052152</ns20:CREDITACCTNO>
                <ns20:CURRENCYMKTCR>1</ns20:CURRENCYMKTCR>
                <ns20:CREDITCURRENCY>ETB</ns20:CREDITCURRENCY>
                <ns20:CREDITVALUEDATE>20211209</ns20:CREDITVALUEDATE>
                <ns20:PROCESSINGDATE>20211209</ns20:PROCESSINGDATE>
                <ns20:gPAYMENTDETAILS>
                    <ns20:PAYMENTDETAILS>YABEX</ns20:PAYMENTDETAILS>
                </ns20:gPAYMENTDETAILS>
                <ns20:CHARGECOMDISPLAY>NO</ns20:CHARGECOMDISPLAY>
                <ns20:COMMISSIONCODE>Debit Plus Charges</ns20:COMMISSIONCODE>
                <ns20:gCOMMISSIONTYPE>
                    <ns20:mCOMMISSIONTYPE>
                        <ns20:COMMISSIONTYPE>CBEWALLETSP</ns20:COMMISSIONTYPE>
                        <ns20:COMMISSIONAMT>ETB9.20</ns20:COMMISSIONAMT>
                    </ns20:mCOMMISSIONTYPE>
                    <ns20:mCOMMISSIONTYPE>
                        <ns20:COMMISSIONTYPE>DRFWALLETSP</ns20:COMMISSIONTYPE>
                        <ns20:COMMISSIONAMT>ETB0.10</ns20:COMMISSIONAMT>
                    </ns20:mCOMMISSIONTYPE>
                    <ns20:mCOMMISSIONTYPE>
                        <ns20:COMMISSIONTYPE>ELWALLETSP</ns20:COMMISSIONTYPE>
                        <ns20:COMMISSIONAMT>ETB0.80</ns20:COMMISSIONAMT>
                    </ns20:mCOMMISSIONTYPE>
                </ns20:gCOMMISSIONTYPE>
                <ns20:CHARGECODE>WAIVE</ns20:CHARGECODE>
                <ns20:PROFITCENTRECUST>1000080127</ns20:PROFITCENTRECUST>
                <ns20:RETURNTODEPT>NO</ns20:RETURNTODEPT>
                <ns20:FEDFUNDS>NO</ns20:FEDFUNDS>
                <ns20:POSITIONTYPE>TR</ns20:POSITIONTYPE>
                <ns20:gTAXTYPE>
                    <ns20:mTAXTYPE>
                        <ns20:TAXTYPE>16</ns20:TAXTYPE>
                        <ns20:TAXAMT>ETB1.50</ns20:TAXAMT>
                    </ns20:mTAXTYPE>
                </ns20:gTAXTYPE>
                <ns20:AMOUNTDEBITED>ETB41.60</ns20:AMOUNTDEBITED>
                <ns20:AMOUNTCREDITED>ETB30.00</ns20:AMOUNTCREDITED>
                <ns20:TOTALCHARGEAMT>ETB11.60</ns20:TOTALCHARGEAMT>
                <ns20:TOTALTAXAMOUNT>ETB1.50</ns20:TOTALTAXAMOUNT>
                <ns20:CREDITCOMPCODE>ET0010535</ns20:CREDITCOMPCODE>
                <ns20:DEBITCOMPCODE>ET0010222</ns20:DEBITCOMPCODE>
                <ns20:LOCAMTDEBITED>41.60</ns20:LOCAMTDEBITED>
                <ns20:LOCAMTCREDITED>30.00</ns20:LOCAMTCREDITED>
                <ns20:LOCTOTTAXAMT>1.50</ns20:LOCTOTTAXAMT>
                <ns20:LOCALCHARGEAMT>11.60</ns20:LOCALCHARGEAMT>
                <ns20:LOCPOSCHGSAMT>11.60</ns20:LOCPOSCHGSAMT>
                <ns20:CUSTGROUPLEVEL>1</ns20:CUSTGROUPLEVEL>
                <ns20:DEBITCUSTOMER>1000080127</ns20:DEBITCUSTOMER>
                <ns20:CREDITCUSTOMER>1010782079</ns20:CREDITCUSTOMER>
                <ns20:DRADVICEREQDYN>Y</ns20:DRADVICEREQDYN>
                <ns20:CRADVICEREQDYN>Y</ns20:CRADVICEREQDYN>
                <ns20:CHARGEDCUSTOMER>1000080127</ns20:CHARGEDCUSTOMER>
                <ns20:TOTRECCOMM>0</ns20:TOTRECCOMM>
                <ns20:TOTRECCOMMLCL>0</ns20:TOTRECCOMMLCL>
                <ns20:TOTRECCHG>0</ns20:TOTRECCHG>
                <ns20:TOTRECCHGLCL>0</ns20:TOTRECCHGLCL>
                <ns20:RATEFIXING>NO</ns20:RATEFIXING>
                <ns20:TOTRECCHGCRCCY>0</ns20:TOTRECCHGCRCCY>
                <ns20:TOTSNDCHGCRCCY>11.60</ns20:TOTSNDCHGCRCCY>
                <ns20:ROUNDTYPE>NATURAL</ns20:ROUNDTYPE>
                <ns20:gOVERRIDE>
                    <ns20:OVERRIDE>STAFF.TXN.AUTH}{</ns20:OVERRIDE>
                </ns20:gOVERRIDE>
                <ns20:COCODE>ET0010001</ns20:COCODE>
                <ns20:SEPACATEG>6502</ns20:SEPACATEG>
                <ns20:PHONENUM>+251913798907</ns20:PHONENUM>
                <ns20:MTOREF>846518494316420061</ns20:MTOREF>
                <ns20:SENDERNAME>ABIY HAILEYESUS MENGISTU</ns20:SENDERNAME>
                <ns20:RECEIVERNAME>BEZA BERHANU ZEGEYE</ns20:RECEIVERNAME>
                <ns20:CEKCS>1713313381.9</ns20:CEKCS>
                <ns20:GPONU>65698.52</ns20:GPONU>
                <ns20:PHONE>+251913323918</ns20:PHONE>
                <ns20:SASEGMENT>,,</ns20:SASEGMENT>
                <ns20:SERVICECODE>YABEX</ns20:SERVICECODE>
                <ns20:TXNCHANNEL>APP</ns20:TXNCHANNEL>
                <ns20:CUSTOMERROLE>CUSTOMER</ns20:CUSTOMERROLE>
            </FUNDSTRANSFERType>
        </ns58:YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	require.NotNil(t, result.Detail)

	detail := result.Detail
	assert.Equal(t, "FT21343YABX1", detail.FTNumber)
	assert.Equal(t, "ACSA", detail.TransactionType)
	assert.Equal(t, "1000263525144", detail.DebitAccountNumber)
	assert.Equal(t, "ETB", detail.DebitCurrency)
	assert.Equal(t, "30.00", detail.DebitAmount)
	assert.Equal(t, "YABX DEBIT", detail.DebitReference)
	assert.Equal(t, "YABX CREDIT", detail.CreditReference)
	assert.Equal(t, "1000517052152", detail.CreditAccountNumber)
	assert.Equal(t, "ETB", detail.CreditCurrency)
	assert.Equal(t, "YABEX", detail.PaymentDetails.PaymentDetail)
	assert.Equal(t, "ETB41.60", detail.DebitAmountWithCurrency)
	assert.Equal(t, "ETB30.00", detail.CreditAmountWithCurrency)
	assert.Equal(t, "ETB11.60", detail.TotalChargeAmount)
	assert.Equal(t, "1.5000", detail.TotalTaxAmount)
	assert.Equal(t, "ETB1.5000", detail.LocalTotalTaxAmount)
	assert.Equal(t, "ETB0.1000", detail.DisasterReservedFund)
	assert.Equal(t, "ETB10.0000", detail.TotalCommisionWithComission)
	assert.Equal(t, "ETB30.0000", detail.OriginalPaidAmount)
	assert.Equal(t, "ABIY HAILEYESUS MENGISTU", detail.DebitAccountHolderName)
	assert.Equal(t, "BEZA BERHANU ZEGEYE", detail.ReceiverName)
	assert.Equal(t, "YABEX", detail.ServiceCode)
	assert.Equal(t, "APP", detail.TransactionChannel)
	assert.Equal(t, "CUSTOMER", detail.CustomerRole)
	assert.Equal(t, "6502", detail.AccountCategory)
	assert.Equal(t, "846518494316420061", detail.TransactionID)
	assert.Len(t, detail.GlobalCommissionType.MultipleCommissionType, 3)
}

func TestParseYabexFundTransferVerifySOAP_TransactionIDFallback(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <YabexDisbursementSuperApp_ValidateResponse>
            <Status>
                <transactionId>FTFALLBACK001</transactionId>
                <successIndicator>Success</successIndicator>
            </Status>
            <FUNDSTRANSFERType>
                <DEBITCURRENCY>ETB</DEBITCURRENCY>
                <CREDITCURRENCY>ETB</CREDITCURRENCY>
                <DEBITAMOUNT>10.00</DEBITAMOUNT>
                <AMOUNTDEBITED>ETB10.00</AMOUNTDEBITED>
                <TOTALCHARGEAMT>ETB0.00</TOTALCHARGEAMT>
                <LOCTOTTAXAMT>0</LOCTOTTAXAMT>
                <LOCALCHARGEAMT>0</LOCALCHARGEAMT>
            </FUNDSTRANSFERType>
        </YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	require.NotNil(t, result.Detail)
	assert.Equal(t, "FTFALLBACK001", result.Detail.FTNumber)
}

func TestParseYabexFundTransferVerifySOAP_SuccessWithoutDetail(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <YabexDisbursementSuperApp_ValidateResponse>
            <Status>
                <transactionId>FT21343YABX1</transactionId>
                <successIndicator>Success</successIndicator>
            </Status>
        </YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	assert.Nil(t, result.Detail)
	assert.Empty(t, result.Messages)
}

func TestParseYabexFundTransferVerifySOAP_MissingStatus(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <YabexDisbursementSuperApp_ValidateResponse>
            <FUNDSTRANSFERType id="FT21343YABX1">
                <DEBITACCTNO>1000263525144</DEBITACCTNO>
            </FUNDSTRANSFERType>
        </YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Missing Status!"}, result.Messages)
}

func TestParseYabexFundTransferVerifySOAP_FailureStatus(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <YabexDisbursementSuperApp_ValidateResponse>
            <Status>
                <transactionId>FT21343YABX1</transactionId>
                <successIndicator>Failure</successIndicator>
                <messages>Insufficient funds</messages>
            </Status>
        </YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Insufficient funds"}, result.Messages)
	assert.Nil(t, result.Detail)
}

func TestParseYabexFundTransferVerifySOAP_FailureUsesMessageId(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <YabexDisbursementSuperApp_ValidateResponse>
            <Status>
                <transactionId>FT21343YABX1</transactionId>
                <messageId>Account is restricted</messageId>
                <successIndicator>Failure</successIndicator>
            </Status>
        </YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Account is restricted"}, result.Messages)
	assert.Nil(t, result.Detail)
}

func TestParseYabexFundTransferVerifySOAP_InvalidResponseType(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <OtherResponse>
            <Status>
                <successIndicator>Success</successIndicator>
            </Status>
        </OtherResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Success)
	assert.Equal(t, []string{"Invalid response type"}, result.Messages)
}

func TestParseYabexFundTransferVerifySOAP_InvalidXML(t *testing.T) {
	xmlData := `<?xml version='1.0' encoding='UTF-8'?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
    <S:Body>
        <YabexDisbursementSuperApp_ValidateResponse>
            <Status>
                <successIndicator>Success</successIndicator>
            </Status>
            <FUNDSTRANSFERType id="FT21343YABX1">
                <unclosedTag>
            </FUNDSTRANSFERType>
        </YabexDisbursementSuperApp_ValidateResponse>
    </S:Body>
</S:Envelope>`

	result, err := ParseYabexFundTransferVerifySOAP(xmlData)
	assert.Error(t, err)
	assert.Nil(t, result)
}
