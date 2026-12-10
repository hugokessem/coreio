package ftdetail

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type Params struct {
	Username    string
	Password    string
	FTReference string
}

type FTDetailParam struct {
	FTReference string
}

func NewFTDetail(param Params) string {
	return fmt.Sprintf(`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cbes="http://temenos.com/CBESUPERAPP">
<soapenv:Header/>
<soapenv:Body>
<cbes:TransactionDetail>
<WebRequestCommon>
<company/>
<password>%s</password>
<userName>%s</userName>
</WebRequestCommon>
<GETFTDETAILSSUPERAPPType>
<enquiryInputCollection>
<columnName>CBE.REF</columnName>
<criteriaValue>%s</criteriaValue>
<operand>EQ</operand>
</enquiryInputCollection>
</GETFTDETAILSSUPERAPPType>
</cbes:TransactionDetail>
</soapenv:Body>
</soapenv:Envelope>`, param.Password, param.Username, param.FTReference)
}

type Envelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    Body     `xml:"Body"`
}

type Body struct {
	TransactionDetailResponse *TransactionDetailResponse `xml:"TransactionDetailResponse"`
}

type TransactionDetailResponse struct {
	Status *struct {
		SuccessIndicator string   `xml:"successIndicator"`
		Messages         []string `xml:"messages"`
	} `xml:"Status"`
	FTDetailType *struct {
		Group *struct {
			Details []rawDetail `xml:"mGETFTDETAILSSUPERAPPDetailType"`
		} `xml:"gGETFTDETAILSSUPERAPPDetailType"`
	} `xml:"GETFTDETAILSSUPERAPPType"`
}

type rawDetail struct {
	Nodes []xmlNode `xml:",any"`
}

type xmlNode struct {
	XMLName xml.Name
	Value   string    `xml:",chardata"`
	Nodes   []xmlNode `xml:",any"`
}

type FTDetailResult struct {
	Success  bool
	Details  []map[string]string
	Messages []string
}

func ParseFTDetailSOAP(xmlData string) (*FTDetailResult, error) {
	var env Envelope
	if err := xml.Unmarshal([]byte(xmlData), &env); err != nil {
		return nil, err
	}

	if env.Body.TransactionDetailResponse == nil {
		return &FTDetailResult{
			Success:  false,
			Messages: []string{"Invalid response type"},
		}, nil
	}

	resp := env.Body.TransactionDetailResponse
	if resp.Status == nil {
		return &FTDetailResult{
			Success:  false,
			Messages: []string{"Missing Status"},
		}, nil
	}

	if strings.ToLower(resp.Status.SuccessIndicator) != "success" {
		messages := resp.Status.Messages
		if len(messages) == 0 {
			messages = []string{"FT detail lookup failed"}
		}
		return &FTDetailResult{
			Success:  false,
			Messages: messages,
		}, nil
	}

	if resp.FTDetailType == nil || resp.FTDetailType.Group == nil || len(resp.FTDetailType.Group.Details) == 0 {
		messages := resp.Status.Messages
		if len(messages) == 0 {
			messages = []string{"No FT detail found"}
		}
		return &FTDetailResult{
			Success:  false,
			Messages: messages,
		}, nil
	}

	details := make([]map[string]string, 0, len(resp.FTDetailType.Group.Details))
	for _, detail := range resp.FTDetailType.Group.Details {
		fields := map[string]string{}
		flatten(detail.Nodes, fields)
		details = append(details, fields)
	}

	return &FTDetailResult{
		Success: true,
		Details: details,
	}, nil
}

func flatten(nodes []xmlNode, out map[string]string) {
	for _, node := range nodes {
		if len(node.Nodes) > 0 {
			flatten(node.Nodes, out)
			continue
		}
		value := strings.TrimSpace(node.Value)
		if value == "" {
			continue
		}
		if prev, ok := out[node.XMLName.Local]; ok {
			out[node.XMLName.Local] = prev + "\n" + value
			continue
		}
		out[node.XMLName.Local] = value
	}
}
