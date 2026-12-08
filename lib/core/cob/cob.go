package cob

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type Params struct {
	Username string
	Password string
	Company  string
}

type COBStatusParam struct {
	Company string
}

func NewCheckCOBStatus(param Params) string {
	return fmt.Sprintf(`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cbes="http://temenos.com/CBESUPERAPP">
<soapenv:Header/>
<soapenv:Body>
<cbes:CheckCOBstatusforSuperApp>
<WebRequestCommon>
<company>%s</company>
<password>%s</password>
<userName>%s</userName>
</WebRequestCommon>
<COBSTATUSSUPERAPPType>
<enquiryInputCollection>
<columnName>@ID</columnName>
<criteriaValue>%s</criteriaValue>
<operand>EQ</operand>
</enquiryInputCollection>
</COBSTATUSSUPERAPPType>
</cbes:CheckCOBstatusforSuperApp>
</soapenv:Body>
</soapenv:Envelope>`, param.Company, param.Password, param.Username, param.Company)
}

type Envelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    Body     `xml:"Body"`
}

type Body struct {
	CheckCOBStatusResponse *CheckCOBStatusResponse `xml:"CheckCOBstatusforSuperAppResponse"`
}

type CheckCOBStatusResponse struct {
	Status *struct {
		SuccessIndicator string   `xml:"successIndicator"`
		Messages         []string `xml:"messages"`
	} `xml:"Status"`
	COBStatusType *struct {
		Group *struct {
			Detail *COBStatusDetail `xml:"mCOBSTATUSSUPERAPPDetailType"`
		} `xml:"gCOBSTATUSSUPERAPPDetailType"`
	} `xml:"COBSTATUSSUPERAPPType"`
}

type COBStatusDetail struct {
	COBStatus string `xml:"COBStatus"`
}

type COBStatusResult struct {
	Success  bool
	Detail   *COBStatusDetail
	Messages []string
}

func ParseCheckCOBStatusSOAP(xmlData string) (*COBStatusResult, error) {
	var env Envelope
	if err := xml.Unmarshal([]byte(xmlData), &env); err != nil {
		return nil, err
	}

	if env.Body.CheckCOBStatusResponse == nil {
		return &COBStatusResult{
			Success:  false,
			Messages: []string{"Invalid response type"},
		}, nil
	}

	resp := env.Body.CheckCOBStatusResponse
	if resp.Status == nil {
		return &COBStatusResult{
			Success:  false,
			Messages: []string{"Missing Status"},
		}, nil
	}

	if strings.ToLower(resp.Status.SuccessIndicator) != "success" {
		messages := resp.Status.Messages
		if len(messages) == 0 {
			messages = []string{"COB status check failed"}
		}
		return &COBStatusResult{
			Success:  false,
			Messages: messages,
		}, nil
	}

	if resp.COBStatusType == nil ||
		resp.COBStatusType.Group == nil ||
		resp.COBStatusType.Group.Detail == nil {
		messages := resp.Status.Messages
		if len(messages) == 0 {
			messages = []string{"No COB status found"}
		}
		return &COBStatusResult{
			Success:  false,
			Messages: messages,
		}, nil
	}

	return &COBStatusResult{
		Success: true,
		Detail: &COBStatusDetail{
			COBStatus: resp.COBStatusType.Group.Detail.COBStatus,
		},
	}, nil
}
