package verifyft

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	fundtrasferverify "github.com/hugokessem/coreio/lib/core/fund_transfer/fund_transfer_verify"
)

type Params struct {
	Username            string
	Password            string
	DebitAccountNumber  string
	DebitCurrency       string
	DebitAmount         string
	CreditAccountNumber string
	MerchantServiceCode string
	SourceChannel       string
	SuperappRole        string
	ClientReference     string
	ServiceCode         string
	SuperappUserCode    string
}

type YabexFundTransferVerifyParams struct {
	Username            string
	Password            string
	DebitAccountNumber  string
	DebitCurrency       string
	DebitAmount         string
	CreditAccountNumber string
	MerchantServiceCode string
	SourceChannel       string
	SuperappRole        string
	ClientReference     string
	ServiceCode         string
	SuperappUserCode    string
}

func NewYabexFundTransferVerify(params Params) string {
	userCodeSplited := strings.Split(params.SuperappUserCode, ":")
	userCode := params.SuperappUserCode
	if len(userCodeSplited) > 1 {
		userCode = userCodeSplited[0]
	}

	if params.DebitCurrency == "" || params.DebitAmount == "" {
		return "DebitCurrency and DebitAmount are Required!"
	}

	return fmt.Sprintf(`
	<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cbes="http://temenos.com/CBESUPERAPP" xmlns:fun="http://temenos.com/FUNDSTRANSFERYABXDISBURSESUPERAPP">
    <soapenv:Header/>
    <soapenv:Body>
        <cbes:YabexDisbursementSuperApp_Validate>
            <WebRequestCommon>
                <company></company>
                <password>%s</password>
                <userName>%s</userName>
            </WebRequestCommon>
            <OfsFunction></OfsFunction>
            <FUNDSTRANSFERYABXDISBURSESUPERAPPType id="">
                <fun:DEBITACCTNO>%s</fun:DEBITACCTNO>
                <fun:DEBITCURRENCY>%s</fun:DEBITCURRENCY>
                <fun:DEBITAMOUNT>%s</fun:DEBITAMOUNT>
                <fun:CREDITACCTNO>%s</fun:CREDITACCTNO>
                <fun:gORDERINGCUST g="1">
                    <fun:ORDERINGCUST>%s</fun:ORDERINGCUST>
                    <fun:ORDERINGCUST>%s</fun:ORDERINGCUST>
                    <fun:ORDERINGCUST>%s</fun:ORDERINGCUST>
                </fun:gORDERINGCUST>
                <fun:ClientReference>%s</fun:ClientReference>
                <fun:ServiceCode>%s</fun:ServiceCode>
                <fun:UserID>%s</fun:UserID>
            </FUNDSTRANSFERYABXDISBURSESUPERAPPType>
        </cbes:YabexDisbursementSuperApp_Validate>
    </soapenv:Body>
</soapenv:Envelope>
	`, params.Password, params.Username,
		params.DebitAccountNumber, params.DebitCurrency, params.DebitAmount, params.CreditAccountNumber,
		params.MerchantServiceCode, params.SourceChannel, params.SuperappRole,
		params.ClientReference, params.ServiceCode, userCode)
}

type Envelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    Body     `xml:"Body"`
}

type Body struct {
	Response *ValidateResponse `xml:"YabexDisbursementSuperApp_ValidateResponse"`
}

type ValidateResponse struct {
	Status           *Status                               `xml:"Status"`
	FundTransferType *fundtrasferverify.FundTransferDetail `xml:"FUNDSTRANSFERType"`
}

type Status struct {
	SuccessIndicator string   `xml:"successIndicator"`
	TransactionId    string   `xml:"transactionId"`
	MessageId        string   `xml:"messageId"`
	Application      string   `xml:"application"`
	Messages         []string `xml:"messages"`
}

func ParseYabexFundTransferVerifySOAP(xmlData string) (*fundtrasferverify.FundTransferVerifyResult, error) {
	var env Envelope
	if err := xml.Unmarshal([]byte(xmlData), &env); err != nil {
		return nil, err
	}

	if env.Body.Response == nil {
		return &fundtrasferverify.FundTransferVerifyResult{
			Success:  false,
			Messages: []string{"Invalid response type"},
		}, nil
	}

	resp := env.Body.Response
	if resp.Status == nil {
		return &fundtrasferverify.FundTransferVerifyResult{
			Success:  false,
			Messages: []string{"Missing Status!"},
		}, nil
	}

	if strings.ToLower(resp.Status.SuccessIndicator) != "success" {
		messages := resp.Status.Messages
		if len(messages) == 0 {
			if msg := strings.TrimSpace(resp.Status.MessageId); msg != "" {
				messages = []string{msg}
			}
		}
		return &fundtrasferverify.FundTransferVerifyResult{
			Success:  false,
			Messages: messages,
		}, nil
	}

	if resp.FundTransferType == nil {
		return &fundtrasferverify.FundTransferVerifyResult{
			Success:  true,
			Messages: []string{},
		}, nil
	}

	ft := resp.FundTransferType
	if strings.TrimSpace(ft.FTNumber) == "" {
		ft.FTNumber = strings.TrimSpace(resp.Status.TransactionId)
	}

	var totalComission float64
	var disasterRecoveryFund float64
	totalTaxAmount, _ := strconv.ParseFloat(ft.LocalTotalTaxAmount, 64)
	debitCurrency := ft.DebitCurrency
	creditCurrency := ft.CreditCurrency
	currency := creditCurrency
	if debitCurrency == creditCurrency {
		currency = debitCurrency
	}

	for _, v := range ft.GlobalCommissionType.MultipleCommissionType {
		if v.CommissionType == "CBECOMSPDIS" || v.CommissionType == "CARDDRT" ||
			v.CommissionType == "DRFWALLETSP" || v.CommissionType == "ECOMDRFSP" ||
			v.CommissionType == "IPSDRFLATSP" || v.CommissionType == "IPSPDRPCSP" {
			if v.CommissionAmount != "" {
				dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
				disasterRecoveryFund += dr
			}
		}
		if v.CommissionType == "COMFTATM" && v.CommissionAmount != "" {
			totalTaxAmount, _ = strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
		}
	}

	totalChargedAmount, _ := strconv.ParseFloat(ft.LocalChargeAmount, 64)
	totalComission = totalChargedAmount - totalTaxAmount - disasterRecoveryFund

	originalDebitAmountStr := strings.TrimSpace(strings.TrimPrefix(ft.DebitAmountWithCurrency, debitCurrency))
	originalDebitAmountWithoutCurrency, err := strconv.ParseFloat(originalDebitAmountStr, 64)
	if err != nil && strings.TrimSpace(ft.DebitAmount) != "" {
		originalDebitAmountWithoutCurrency, err = strconv.ParseFloat(strings.TrimSpace(ft.DebitAmount), 64)
		if err != nil {
			originalDebitAmountWithoutCurrency = 0
		}
	}

	var originalTotalChargeAmountWithoutCurrency float64
	trimmedTotalChargeAmount := strings.TrimSpace(ft.TotalChargeAmount)
	if trimmedTotalChargeAmount != "" {
		originalTotalChargeAmountWithoutCurrency, err = strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(trimmedTotalChargeAmount, debitCurrency)), 64)
		if err != nil {
			originalTotalChargeAmountWithoutCurrency, err = strconv.ParseFloat(trimmedTotalChargeAmount, 64)
			if err != nil {
				originalTotalChargeAmountWithoutCurrency = 0
			}
		}
	}

	originalPaidAmount := originalDebitAmountWithoutCurrency - originalTotalChargeAmountWithoutCurrency

	return &fundtrasferverify.FundTransferVerifyResult{
		Success: true,
		Detail: &fundtrasferverify.FundTransferDetail{
			FTNumber:                           ft.FTNumber,
			TransactionType:                    ft.TransactionType,
			DebitAccountNumber:                 ft.DebitAccountNumber,
			CurrencyMarketDebit:                ft.CurrencyMarketDebit,
			DebitCurrency:                      ft.DebitCurrency,
			DebitAmount:                        ft.DebitAmount,
			DebitValueDate:                     ft.DebitValueDate,
			DebitReference:                     ft.DebitReference,
			CreditReference:                    ft.CreditReference,
			CreditAccountNumber:                ft.CreditAccountNumber,
			CurrencyMarketCredit:               ft.CurrencyMarketCredit,
			CreditCurrency:                     ft.CreditCurrency,
			CreditValidationDare:               ft.CreditValidationDare,
			ProcessingDate:                     ft.ProcessingDate,
			PaymentDetails:                     ft.PaymentDetails,
			ChargeCommisionDisplay:             ft.ChargeCommisionDisplay,
			CommissionCode:                     ft.CommissionCode,
			GlobalCommissionType:               ft.GlobalCommissionType,
			ChargeCode:                         ft.ChargeCode,
			ProfitCentreCustomer:               ft.ProfitCentreCustomer,
			ReturnToDept:                       ft.ReturnToDept,
			FedFunds:                           ft.FedFunds,
			PositionType:                       ft.PositionType,
			GlobalTaxType:                      ft.GlobalTaxType,
			DebitAmountWithCurrency:            ft.DebitAmountWithCurrency,
			CreditAmountWithCurrency:           ft.CreditAmountWithCurrency,
			TotalChargeAmount:                  ft.TotalChargeAmount,
			TotalTaxAmount:                     fmt.Sprintf("%.4f", totalTaxAmount),
			DeliveryOutRef:                     ft.DeliveryOutRef,
			CreditCompanyCode:                  ft.CreditCompanyCode,
			DebitCompanyCode:                   ft.DebitCompanyCode,
			LocalAmountDebited:                 ft.LocalAmountDebited,
			LocalAmountCredited:                ft.LocalAmountCredited,
			LocalTotalTaxAmount:                fmt.Sprintf("%s%.4f", currency, totalTaxAmount),
			LocalChargeAmount:                  ft.LocalChargeAmount,
			LocalPositionChargesAmount:         ft.LocalPositionChargesAmount,
			CustomerGroupLevel:                 ft.CustomerGroupLevel,
			DebitCustomer:                      ft.DebitCustomer,
			CreditCustomer:                     ft.CreditCustomer,
			DebitAdviceRequired:                ft.DebitAdviceRequired,
			CreditAdviceRequired:               ft.CreditAdviceRequired,
			ChargedCustomer:                    ft.ChargedCustomer,
			TotalReceivedCommission:            ft.TotalReceivedCommission,
			TotalReceivedCommissionLocal:       ft.TotalReceivedCommissionLocal,
			TotalReceivedCharge:                ft.TotalReceivedCharge,
			TotalReceivedChargeLocal:           ft.TotalReceivedChargeLocal,
			RateFixing:                         ft.RateFixing,
			TotalReceivedChargeCurrency:        ft.TotalReceivedChargeCurrency,
			TotalSentChargeCurrency:            ft.TotalSentChargeCurrency,
			AuthDate:                           ft.AuthDate,
			RoundType:                          ft.RoundType,
			GlobalStatementNumbers:             ft.GlobalStatementNumbers,
			GlobalOverride:                     ft.GlobalOverride,
			CurrentNumber:                      ft.CurrentNumber,
			GlobalInputter:                     ft.GlobalInputter,
			GlobalDateTime:                     ft.GlobalDateTime,
			Authoriser:                         ft.Authoriser,
			CompanyCode:                        ft.CompanyCode,
			DepartmentCode:                     ft.DepartmentCode,
			InputVersion:                       ft.InputVersion,
			AuthVersion:                        ft.AuthVersion,
			TransactionID:                      ft.TransactionID,
			DebitAccountHolderName:             ft.DebitAccountHolderName,
			ReceiverName:                       ft.ReceiverName,
			ServiceCode:                        ft.ServiceCode,
			DebitAccountCurrentWorkingBalance:  ft.DebitAccountCurrentWorkingBalance,
			CreditAccountCurrentWorkingBalance: ft.CreditAccountCurrentWorkingBalance,
			CustomerRole:                       ft.CustomerRole,
			TransactionChannel:                 ft.TransactionChannel,
			BudgetType:                         ft.BudgetType,
			CreditPhoneNumner:                  ft.CreditPhoneNumner,
			DebitPhoneNumner:                   ft.DebitPhoneNumner,
			TreasuryRate:                       ft.TreasuryRate,
			DisasterReservedFund:               fmt.Sprintf("%s%.4f", currency, disasterRecoveryFund),
			OriginalPaidAmount:                 fmt.Sprintf("%s%.4f", debitCurrency, originalPaidAmount),
			TotalCommisionWithComission:        fmt.Sprintf("%s%.4f", debitCurrency, totalComission),
			Segment:                            ft.Segment,
			DailyTransaction:                   ft.DailyTransaction,
			AccountCategory:                    ft.AccountCategory,
			CustomerName:                       ft.CustomerName,
		},
		Messages: resp.Status.Messages,
	}, nil
}
