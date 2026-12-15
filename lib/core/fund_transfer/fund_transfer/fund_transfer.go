// Package fundtransfer provides SOAP XML generators and parsers
// for core banking fund transfer requests.
package fundtransfer

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	frauddetection "github.com/hugokessem/coreio/lib/core/fraud_detection"
	"gitlab.com/bersufekadgetachew/cbe-super-app-shared/shared/survey"
)

type Params struct {
	Username            string
	Password            string
	DebitAccountNumber  string
	DebitCurrency       string
	CreditAccountNumber string
	CreditAmount        string
	CreditCurrency      string
	DebitReference      string
	CreditReference     string
	DebitAmount         string
	TransactionID       string
	PaymentDetail       []string
	ServiceCode         string
	CustomerSegment     string
	ChannelType         string
	SuperappUserCode    string
	Key                 string
	BranchCode          string
	IsSurveyEnabled     bool
	IsFraudCheckEnabled bool
	OmitBranchCode      bool
	SurveyRules         []survey.SurveyRule
	Meta                frauddetection.FraudAPIPayload
}

type Currency string

const (
	ETB Currency = "ETB"
	USD Currency = "USD"
	EUR Currency = "EUR"
	GPB Currency = "GBP"
)

type FundTransferParam struct {
	DebitAccountNumber  string
	DebitAmount         string
	DebitCurrency       string
	CreditAccountNumber string
	CreditAmount        string
	CreditCurrency      string
	DebitReference      string
	CreditReference     string
	TransactionID       string
	PaymentDetail       []string
	ServiceCode         string // service type
	CustomerSegment     string // role
	ChannelType         string // ussd, app, internet_banking
	SuperappUserCode    string
	BranchCode          string
	Key                 string
	IsFraudCheckEnabled bool
	IsSurveyEnabled     bool
	OmitBranchCode      bool
	SurveyRules         []survey.SurveyRule
	Meta                frauddetection.FraudAPIPayload
}

func NewFundTransfer(params Params) string {
	userCodeSplited := strings.Split(params.SuperappUserCode, ":")
	var userCode string
	if len(userCodeSplited) == 1 {
		userCode = params.SuperappUserCode
	} else {
		userCode = userCodeSplited[0]
	}

	companyCode := fmt.Sprintf(`<company>%s</company>`, params.BranchCode)
	if params.OmitBranchCode {
		companyCode = `<company/>`
	}

	// fmt.Println("userCode: ", userCode, "userCodeSplited: ", userCodeSplited)
	var details []string
	if params.CreditCurrency == "" || params.DebitCurrency == "" {
		return "Both CreditCurrency and DebitCurrency are Requried!"
	}

	if params.CreditAmount != "" && params.DebitAmount != "" {
		return "Both CreditAmount and DebitAmount cannot be provided together!"
	}

	var paymentDetails string
	if len(params.PaymentDetail) > 0 {
		lines := make([]string, len(params.PaymentDetail))
		for i, v := range params.PaymentDetail {
			lines[i] = fmt.Sprintf("<fun:PAYMENTDETAILS>%s</fun:PAYMENTDETAILS>", v)
		}
		paymentDetails = fmt.Sprintf(`
			<fun:gPAYMENTDETAILS g="1">
				%s
			</fun:gPAYMENTDETAILS>`,
			strings.Join(lines, "\n"))
	}

	if params.CreditCurrency == params.DebitCurrency || params.DebitAmount != "" {
		details = append(details, fmt.Sprintf(`
			<fun:DEBITACCTNO>%s</fun:DEBITACCTNO>
            <fun:DEBITCURRENCY>%s</fun:DEBITCURRENCY>
			<fun:DEBITAMOUNT>%s</fun:DEBITAMOUNT>
			<fun:DEBITTHEIRREF>%s</fun:DEBITTHEIRREF>
			<fun:CREDITTHEIRREF>%s</fun:CREDITTHEIRREF>
			<fun:CREDITACCTNO>%s</fun:CREDITACCTNO>
			<fun:CREDITCURRENCY>%s</fun:CREDITCURRENCY>
			`, params.DebitAccountNumber, params.DebitCurrency, params.DebitAmount, params.DebitReference, params.CreditReference, params.CreditAccountNumber, params.CreditCurrency))

	} else {
		details = append(details, fmt.Sprintf(`
			<fun:DEBITACCTNO>%s</fun:DEBITACCTNO>
            <fun:DEBITCURRENCY>%s</fun:DEBITCURRENCY>
			<fun:DEBITTHEIRREF>%s</fun:DEBITTHEIRREF>
			<fun:CREDITTHEIRREF>%s</fun:CREDITTHEIRREF>
			<fun:CREDITACCTNO>%s</fun:CREDITACCTNO>
			<fun:CREDITCURRENCY>%s</fun:CREDITCURRENCY>
			<fun:CREDITAMOUNT>%s</fun:CREDITAMOUNT>
			`, params.DebitAccountNumber, params.DebitCurrency, params.DebitReference, params.CreditReference, params.CreditAccountNumber, params.CreditCurrency, params.CreditAmount))
	}

	return fmt.Sprintf(
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cbes="http://temenos.com/CBESUPERAPP" xmlns:fun="http://temenos.com/FUNDSTRANSFERFTTXNSUPERAPP">
		<soapenv:Header/>
		<soapenv:Body>
			<cbes:AccountTransfer>
				<WebRequestCommon>
					%s
					<password>%s</password>
					<userName>%s</userName>
				</WebRequestCommon>
				<OfsFunction></OfsFunction>
				<FUNDSTRANSFERFTTXNSUPERAPPType id="">
					%s
					%s
					<fun:ClientReference>%s</fun:ClientReference>
					<fun:ServiceCode>%s</fun:ServiceCode>
					<fun:CustomerRole>%s</fun:CustomerRole>
					<fun:ChannelType>%s</fun:ChannelType>
	            <fun:UserID>%s</fun:UserID>
				</FUNDSTRANSFERFTTXNSUPERAPPType>
			</cbes:AccountTransfer>
		</soapenv:Body>
		</soapenv:Envelope>
`, companyCode, params.Password, params.Username, strings.Join(details, "\n"), paymentDetails, params.TransactionID, params.ServiceCode, params.CustomerSegment, params.ChannelType, userCode)
}

type Envelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    Body     `xml:"Body"`
}

type Body struct {
	FundTransferResponse *FundTransferResponse `xml:"AccountTransferResponse"`
}

type FundTransferDetail struct {
	XMLName              xml.Name `xml:"FUNDSTRANSFERType"`
	FTNumber             string   `xml:"id,attr"`
	TransactionType      string   `xml:"TRANSACTIONTYPE"`
	DebitAccountNumber   string   `xml:"DEBITACCTNO"`
	CurrencyMarketDebit  string   `xml:"CURRENCYMKTDR"`
	DebitCurrency        string   `xml:"DEBITCURRENCY"`
	DebitAmount          string   `xml:"DEBITAMOUNT"`
	DebitValueDate       string   `xml:"DEBITVALUEDATE"`
	DebitReference       string   `xml:"DEBITTHEIRREF"`
	CreditReference      string   `xml:"CREDITTHEIRREF"`
	CreditAccountNumber  string   `xml:"CREDITACCTNO"`
	CurrencyMarketCredit string   `xml:"CURRENCYMKTCR"`
	CreditCurrency       string   `xml:"CREDITCURRENCY"`
	CreditValidationDare string   `xml:"CREDITVALUEDATE"`
	ProcessingDate       string   `xml:"PROCESSINGDATE"`
	PaymentDetails       struct {
		PaymentDetail string `xml:"PAYMENTDETAILS"`
	} `xml:"gPAYMENTDETAILS"`
	ChargeCommisionDisplay string `xml:"CHARGECOMDISPLAY"`
	CommissionCode         string `xml:"COMMISSIONCODE"`
	GlobalCommissionType   struct {
		MultipleCommissionType []struct {
			CommissionType   string `xml:"COMMISSIONTYPE"`
			CommissionAmount string `xml:"COMMISSIONAMT"`
		} `xml:"mCOMMISSIONTYPE"`
	} `xml:"gCOMMISSIONTYPE"`
	ChargeCode           string `xml:"CHARGECODE"`
	ProfitCentreCustomer string `xml:"PROFITCENTRECUST"`
	ReturnToDept         string `xml:"RETURNTODEPT"`
	FedFunds             string `xml:"FEDFUNDS"`
	PositionType         string `xml:"POSITIONTYPE"`
	GlobalTaxType        struct {
		MultipleTaxType []struct {
			TaxType   string `xml:"TAXTYPE"`
			TaxAmount string `xml:"TAXAMT"`
		} `xml:"mTAXTYPE"`
	} `xml:"gTAXTYPE"`
	DebitAmountWithCurrency  string `xml:"AMOUNTDEBITED"`
	CreditAmountWithCurrency string `xml:"AMOUNTCREDITED"`
	TotalChargeAmount        string `xml:"TOTALCHARGEAMT"`
	TotalTaxAmount           string `xml:"TOTALTAXAMOUNT"`
	DeliveryOutRef           struct {
		MultipleDeliveryOutRef []string `xml:"DELIVERYOUTREF"`
	} `xml:"gDELIVERYOUTREF"`
	TreasuryRate                 string `xml:"TREASURYRATE"`
	CreditCompanyCode            string `xml:"CREDITCOMPCODE"`
	DebitCompanyCode             string `xml:"DEBITCOMPCODE"`
	LocalAmountDebited           string `xml:"LOCAMTDEBITED"`
	LocalAmountCredited          string `xml:"LOCAMTCREDITED"`
	LocalTotalTaxAmount          string `xml:"LOCTOTTAXAMT"`
	LocalChargeAmount            string `xml:"LOCALCHARGEAMT"`
	LocalPositionChargesAmount   string `xml:"LOCPOSCHGSAMT"`
	CustomerGroupLevel           string `xml:"CUSTGROUPLEVEL"`
	DebitCustomer                string `xml:"DEBITCUSTOMER"`
	CreditCustomer               string `xml:"CREDITCUSTOMER"`
	DebitAdviceRequired          string `xml:"DRADVICEREQDYN"`
	CreditAdviceRequired         string `xml:"CRADVICEREQDYN"`
	ChargedCustomer              string `xml:"CHARGEDCUSTOMER"`
	TotalReceivedCommission      string `xml:"TOTRECCOMM"`
	TotalReceivedCommissionLocal string `xml:"TOTRECCOMMLCL"`
	TotalReceivedCharge          string `xml:"TOTRECCHG"`
	TotalReceivedChargeLocal     string `xml:"TOTRECCHGLCL"`
	RateFixing                   string `xml:"RATEFIXING"`
	TotalReceivedChargeCurrency  string `xml:"TOTRECCHGCRCCY"`
	TotalSentChargeCurrency      string `xml:"TOTSNDCHGCRCCY"`
	AuthDate                     string `xml:"AUTHDATE"`
	RoundType                    string `xml:"ROUNDTYPE"`
	GlobalStatementNumbers       struct {
		MultipleStatementNumbers []string `xml:"STMTNOS"`
	} `xml:"gSTMTNOS"`
	GlobalOverride struct {
		Override []string `xml:"OVERRIDE"`
	} `xml:"gOVERRIDE"`
	CurrentNumber  string `xml:"CURRNO"`
	GlobalInputter struct {
		Inputter string `xml:"INPUTTER"`
	} `xml:"gINPUTTER"`
	GlobalDateTime struct {
		DateTime string `xml:"DATETIME"`
	} `xml:"gDATETIME"`
	Authoriser                         string `xml:"AUTHORISER"`
	CompanyCode                        string `xml:"COCODE"`
	DepartmentCode                     string `xml:"DEPTCODE"`
	InputVersion                       string `xml:"LINPUTVERSION"`
	AuthVersion                        string `xml:"LAUTHVERSION"`
	TransactionID                      string `xml:"MTOREF"`
	DebitAccountHolderName             string `xml:"SENDERNAME"`
	ReceiverName                       string `xml:"RECEIVERNAME"`
	ServiceCode                        string `xml:"SERVICECODE"`
	DebitAccountCurrentWorkingBalance  string `xml:"CEKCS"`
	CreditAccountCurrentWorkingBalance string `xml:"GPONU"`
	DisasterReservedFund               string `xml:"DISASTERRESERVEFUND"`
	OriginalPaidAmount                 string `xml:"ORIGPAIDAMT"`
	TotalCommisionWithComission        string `xml:"TOTALCOMISSON"`
	CreditPhoneNumber                  string `xml:"PHONENUM"`
}

type FundTransferResponse struct {
	Status *struct {
		SuccessIndicator string   `xml:"successIndicator"`
		TransactionID    string   `xml:"transactionId"`
		Application      string   `xml:"application"`
		Messages         []string `xml:"messages"`
	} `xml:"Status"`
	FundTransferType *FundTransferDetail `xml:"FUNDSTRANSFERType"`
}

type FundTransferResult struct {
	Success       bool
	Detail        *FundTransferDetail
	SurveyResults *survey.SurveyResult
	Messages      []string
}

func ParseFundTransferSOAP(xmlData string) (*FundTransferResult, error) {
	var env Envelope
	if err := xml.Unmarshal([]byte(xmlData), &env); err != nil {
		return nil, err
	}

	if env.Body.FundTransferResponse != nil {
		resp := env.Body.FundTransferResponse
		if resp.Status == nil {
			return &FundTransferResult{
				Success:       false,
				SurveyResults: nil,
				Messages:      []string{"Missing Status"},
			}, nil
		}

		if strings.ToLower(resp.Status.SuccessIndicator) != "success" {

			return &FundTransferResult{
				Success:       false,
				SurveyResults: nil,
				Messages:      resp.Status.Messages,
			}, nil
		}

		if resp.FundTransferType == nil {
			return &FundTransferResult{
				Success:       true,
				SurveyResults: nil,
				Messages:      []string{},
			}, nil
		}

		var totalComission float64
		var disasterRecoveryFund float64
		totalTaxAmount, _ := strconv.ParseFloat(resp.FundTransferType.LocalTotalTaxAmount, 64)
		debitCurrency := resp.FundTransferType.DebitCurrency
		creditCurrency := resp.FundTransferType.CreditCurrency
		var currency string
		if debitCurrency == creditCurrency {
			currency = debitCurrency
		} else {
			currency = creditCurrency
		}
		for _, v := range resp.FundTransferType.GlobalCommissionType.MultipleCommissionType {
			// REMAINIG
			if v.CommissionType == "CBECOMSPDIS" {
				if v.CommissionAmount != "" {
					dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
					disasterRecoveryFund += dr
				}
			}

			// VCARD, PMCARD, LOCAL CARD
			if v.CommissionType == "CARDDRT" {
				if v.CommissionAmount != "" {
					dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
					disasterRecoveryFund += dr
				}
			}

			// CARD
			if v.CommissionType == "COMFTATM" {
				if v.CommissionAmount != "" {
					totalTaxAmount, _ = strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64) // vat
				}
			}

			// TELEBURR, MPESA, EBIRR
			if v.CommissionType == "DRFWALLETSP" {
				if v.CommissionAmount != "" {
					dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
					disasterRecoveryFund += dr
				}
			}

			// ECOMMERCE
			if v.CommissionType == "ECOMDRFSP" {
				if v.CommissionAmount != "" {
					dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
					disasterRecoveryFund += dr
				}
			}

			// IPS
			if v.CommissionType == "IPSDRFLATSP" {
				if v.CommissionAmount != "" {
					dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
					disasterRecoveryFund += dr
				}
			}

			if v.CommissionType == "IPSPDRPCSP" {
				if v.CommissionAmount != "" {
					dr, _ := strconv.ParseFloat(strings.TrimPrefix(v.CommissionAmount, currency), 64)
					disasterRecoveryFund += dr
				}
			}
		}
		totalChargedAmount, _ := strconv.ParseFloat(resp.FundTransferType.LocalChargeAmount, 64)
		totalComission = totalChargedAmount - totalTaxAmount - disasterRecoveryFund
		originalDebitAmountStr := strings.TrimSpace(strings.TrimPrefix(resp.FundTransferType.DebitAmountWithCurrency, debitCurrency))
		originalDebitAmountWithoutCurrency, err := strconv.ParseFloat(originalDebitAmountStr, 64)
		if err != nil && strings.TrimSpace(resp.FundTransferType.DebitAmount) != "" {
			originalDebitAmountWithoutCurrency, err = strconv.ParseFloat(strings.TrimSpace(resp.FundTransferType.DebitAmount), 64)
			if err != nil {
				originalDebitAmountWithoutCurrency = 0
			}
		}

		var originalTotalChargeAmountWithoutCurrency float64
		trimmedTotalChargeAmount := strings.TrimSpace(resp.FundTransferType.TotalChargeAmount)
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
		originalPaidAmountWithCurrency := fmt.Sprintf("%s%.4f", debitCurrency, originalPaidAmount)
		totalServiceChargeWithCurrency := fmt.Sprintf("%s%.4f", debitCurrency, totalComission)
		totalTaxAmountWithCurrency := fmt.Sprintf("%s%.4f", debitCurrency, totalTaxAmount)
		disasterRecoveryFundWithCurrency := fmt.Sprintf("%s%.4f", currency, disasterRecoveryFund)

		return &FundTransferResult{
			Success: true,
			Detail: &FundTransferDetail{
				FTNumber:                           resp.FundTransferType.FTNumber,
				TransactionType:                    resp.FundTransferType.TransactionType,
				DebitAccountNumber:                 resp.FundTransferType.DebitAccountNumber,
				CurrencyMarketDebit:                resp.FundTransferType.CurrencyMarketDebit,
				DebitCurrency:                      resp.FundTransferType.DebitCurrency,
				DebitAmount:                        resp.FundTransferType.DebitAmount,
				DebitValueDate:                     resp.FundTransferType.DebitValueDate,
				DebitReference:                     resp.FundTransferType.DebitReference,
				CreditReference:                    resp.FundTransferType.CreditReference,
				CreditAccountNumber:                resp.FundTransferType.CreditAccountNumber,
				CurrencyMarketCredit:               resp.FundTransferType.CurrencyMarketCredit,
				CreditCurrency:                     resp.FundTransferType.CreditCurrency,
				CreditValidationDare:               resp.FundTransferType.CreditValidationDare,
				ProcessingDate:                     resp.FundTransferType.ProcessingDate,
				PaymentDetails:                     resp.FundTransferType.PaymentDetails,
				ChargeCommisionDisplay:             resp.FundTransferType.ChargeCommisionDisplay,
				CommissionCode:                     resp.FundTransferType.CommissionCode,
				GlobalCommissionType:               resp.FundTransferType.GlobalCommissionType,
				ChargeCode:                         resp.FundTransferType.ChargeCode,
				ProfitCentreCustomer:               resp.FundTransferType.ProfitCentreCustomer,
				ReturnToDept:                       resp.FundTransferType.ReturnToDept,
				FedFunds:                           resp.FundTransferType.FedFunds,
				PositionType:                       resp.FundTransferType.PositionType,
				GlobalTaxType:                      resp.FundTransferType.GlobalTaxType,
				DebitAmountWithCurrency:            resp.FundTransferType.DebitAmountWithCurrency,
				CreditAmountWithCurrency:           resp.FundTransferType.CreditAmountWithCurrency,
				TotalChargeAmount:                  resp.FundTransferType.TotalChargeAmount,
				TotalTaxAmount:                     fmt.Sprintf("%.4f", totalTaxAmount),
				DeliveryOutRef:                     resp.FundTransferType.DeliveryOutRef,
				CreditCompanyCode:                  resp.FundTransferType.CreditCompanyCode,
				DebitCompanyCode:                   resp.FundTransferType.DebitCompanyCode,
				LocalAmountDebited:                 resp.FundTransferType.LocalAmountDebited,
				LocalAmountCredited:                resp.FundTransferType.LocalAmountCredited,
				LocalTotalTaxAmount:                totalTaxAmountWithCurrency,
				LocalChargeAmount:                  resp.FundTransferType.LocalChargeAmount,
				LocalPositionChargesAmount:         resp.FundTransferType.LocalPositionChargesAmount,
				CustomerGroupLevel:                 resp.FundTransferType.CustomerGroupLevel,
				DebitCustomer:                      resp.FundTransferType.DebitCustomer,
				CreditCustomer:                     resp.FundTransferType.CreditCustomer,
				DebitAdviceRequired:                resp.FundTransferType.DebitAdviceRequired,
				CreditAdviceRequired:               resp.FundTransferType.CreditAdviceRequired,
				ChargedCustomer:                    resp.FundTransferType.ChargedCustomer,
				TotalReceivedCommission:            resp.FundTransferType.TotalReceivedCommission,
				TotalReceivedCommissionLocal:       resp.FundTransferType.TotalReceivedCommissionLocal,
				TotalReceivedCharge:                resp.FundTransferType.TotalReceivedCharge,
				TotalReceivedChargeLocal:           resp.FundTransferType.TotalReceivedChargeLocal,
				RateFixing:                         resp.FundTransferType.RateFixing,
				TotalReceivedChargeCurrency:        resp.FundTransferType.TotalReceivedChargeCurrency,
				TotalSentChargeCurrency:            resp.FundTransferType.TotalSentChargeCurrency,
				AuthDate:                           resp.FundTransferType.AuthDate,
				RoundType:                          resp.FundTransferType.RoundType,
				GlobalStatementNumbers:             resp.FundTransferType.GlobalStatementNumbers,
				GlobalOverride:                     resp.FundTransferType.GlobalOverride,
				CurrentNumber:                      resp.FundTransferType.CurrentNumber,
				GlobalInputter:                     resp.FundTransferType.GlobalInputter,
				GlobalDateTime:                     resp.FundTransferType.GlobalDateTime,
				Authoriser:                         resp.FundTransferType.Authoriser,
				CompanyCode:                        resp.FundTransferType.CompanyCode,
				DepartmentCode:                     resp.FundTransferType.DepartmentCode,
				InputVersion:                       resp.FundTransferType.InputVersion,
				AuthVersion:                        resp.FundTransferType.AuthVersion,
				TransactionID:                      resp.FundTransferType.TransactionID,
				DebitAccountHolderName:             resp.FundTransferType.DebitAccountHolderName,
				ReceiverName:                       resp.FundTransferType.ReceiverName,
				ServiceCode:                        resp.FundTransferType.ServiceCode,
				DebitAccountCurrentWorkingBalance:  resp.FundTransferType.DebitAccountCurrentWorkingBalance,
				CreditAccountCurrentWorkingBalance: resp.FundTransferType.CreditAccountCurrentWorkingBalance,
				TreasuryRate:                       resp.FundTransferType.TreasuryRate,
				DisasterReservedFund:               disasterRecoveryFundWithCurrency,
				OriginalPaidAmount:                 originalPaidAmountWithCurrency,
				TotalCommisionWithComission:        totalServiceChargeWithCurrency,
				CreditPhoneNumber:                  resp.FundTransferType.CreditPhoneNumber,
			},
			SurveyResults: nil,
			Messages:      resp.Status.Messages,
		}, nil
	}

	return &FundTransferResult{
		Success:       false,
		SurveyResults: nil,
		Messages:      []string{"Invalid response type"},
	}, nil
}
