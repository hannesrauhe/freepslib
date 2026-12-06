package freepslib

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

const onTelService = "X_AVM-DE_OnTel"

// CallType is the Type field of an entry in the fritzbox call list.
type CallType int

const (
	CallIncoming CallType = 1
	CallOutgoing CallType = 2
	CallMissed   CallType = 3
)

func (c CallType) String() string {
	switch c {
	case CallIncoming:
		return "incoming"
	case CallOutgoing:
		return "outgoing"
	case CallMissed:
		return "missed"
	}
	return "unknown"
}

// AvmCall is one entry of the call list handed out by X_AVM-DE_OnTel:GetCallList.
// The answering machine reports its messages in the same format.
type AvmCall struct {
	Id           int      `xml:"Id" json:"id"`
	Type         CallType `xml:"Type" json:"type"`
	Caller       string   `xml:"Caller" json:"caller"`
	Called       string   `xml:"Called" json:"called"`
	CalledNumber string   `xml:"CalledNumber" json:"calledNumber"`
	Name         string   `xml:"Name" json:"name"`
	Numbertype   string   `xml:"Numbertype" json:"numbertype"`
	Device       string   `xml:"Device" json:"device"`
	Port         string   `xml:"Port" json:"port"`
	Date         string   `xml:"Date" json:"date"`
	Duration     string   `xml:"Duration" json:"duration"`
	Count        string   `xml:"Count" json:"count"`
	Path         string   `xml:"Path" json:"path"`
}

// decodeRepeated collects every element with the given name, at any depth.
// The fritzbox wraps lists differently per FRITZ!OS version and service.
func decodeRepeated[T any](byt []byte, elementName string) ([]T, error) {
	dec := xml.NewDecoder(bytes.NewReader(byt))
	res := []T{}
	for {
		t, err := dec.Token()
		if err == io.EOF {
			return res, nil
		}
		if err != nil {
			return nil, fmt.Errorf("cannot parse XML response: %w", err)
		}
		se, ok := t.(xml.StartElement)
		if !ok || !strings.EqualFold(se.Name.Local, elementName) {
			continue
		}
		var element T
		if err := dec.DecodeElement(&element, &se); err != nil {
			return nil, fmt.Errorf("cannot parse XML response: %w", err)
		}
		res = append(res, element)
	}
}

func parseCallList(byt []byte) ([]AvmCall, error) {
	return decodeRepeated[AvmCall](byt, "Call")
}

// GetCalls returns the call list of the fritzbox, newest entry first.
func (f *Freeps) GetCalls() ([]AvmCall, error) {
	byt, err := f.queryTR64List(onTelService, "GetCallList", "NewType", 0, "NewCallListURL")
	if err != nil {
		return nil, err
	}
	return parseCallList(byt)
}
