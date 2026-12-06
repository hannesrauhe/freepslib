package freepslib

// Call list, answering machines and their recordings. The metadata is read over TR-064
// (X_AVM-DE_OnTel and X_AVM-DE_TAM), which hands out the lists as XML files that are
// fetched from the web interface. Only the recordings need a logged-in session.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/hannesrauhe/freepslib/fritzbox_upnp"
)

const (
	onTelService = "X_AVM-DE_OnTel"
	tamService   = "X_AVM-DE_TAM"
)

/****** TR-064 HELPERS *****/

// callTR64 calls a TR-064 action and returns the response keyed by argument name ("NewMessages").
// The upnp layer keys its result by state variable name, which is not stable between FRITZ!OS versions.
func (f *Freeps) callTR64(serviceName string, actionName string, arg *fritzbox_upnp.ActionArgument) (map[string]interface{}, error) {
	action, err := f.getAction(serviceName, actionName)
	if err != nil {
		return nil, err
	}
	rmap, err := action.Call(arg)
	if err != nil {
		return nil, fmt.Errorf("cannot call action %v: %w", actionName, err)
	}
	res := make(map[string]interface{}, len(rmap))
	for argName, argument := range action.ArgumentMap {
		if argument.Direction != "out" || argument.StateVariable == nil {
			continue
		}
		if v, ok := rmap[argument.StateVariable.Name]; ok {
			res[argName] = v
		}
	}
	return res, nil
}

// queryTR64List calls an action that only hands out the URL of an XML list, and retrieves that list.
// The URL carries a session id, so the whole exchange is repeated once if fetching the list fails.
// AVM names the url argument differently per action, so all candidates are tried.
func (f *Freeps) queryTR64List(serviceName string, actionName string, argName string, argValue interface{}, urlArgNames ...string) ([]byte, error) {
	var arg *fritzbox_upnp.ActionArgument
	if argName != "" {
		arg = &fritzbox_upnp.ActionArgument{Name: argName, Value: argValue}
	}

	var err error
	for i := 0; i < 2; i++ {
		var res map[string]interface{}
		res, err = f.callTR64(serviceName, actionName, arg)
		if err != nil {
			return nil, err
		}
		listURL := ""
		for _, name := range urlArgNames {
			if url, ok := res[name].(string); ok {
				listURL = url
				break
			}
		}
		if listURL == "" {
			// some actions return the list as inline XML instead of a URL
			for _, v := range res {
				if s, ok := v.(string); ok && strings.HasPrefix(strings.TrimSpace(s), "<") {
					return []byte(s), nil
				}
			}
			return nil, fmt.Errorf("%v: none of %v found in response: %v", actionName, urlArgNames, res)
		}
		var byt []byte
		byt, err = f.getURL(listURL)
		if err == nil {
			return byt, nil
		}
		f.logger.Debugf("Cannot fetch list from %v: %v", listURL, err)
	}
	return nil, err
}

/****** CALL LIST *****/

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

// GetCalls returns the call list of the fritzbox, newest entry first.
func (f *Freeps) GetCalls() ([]AvmCall, error) {
	byt, err := f.queryTR64List(onTelService, "GetCallList", "NewType", 0, "NewCallListURL")
	if err != nil {
		return nil, err
	}
	// xml.Unmarshal ignores the name of the root element, which differs per list (root/List/Root).
	var list struct {
		Calls []AvmCall `xml:"Call"`
	}
	err = xml.Unmarshal(byt, &list)
	return list.Calls, err
}

/****** ANSWERING MACHINES *****/

// AvmTAM is one answering machine of the fritzbox.
type AvmTAM struct {
	Index   int    `xml:"Index" json:"index"`
	Display bool   `xml:"Display" json:"display"`
	Enable  bool   `xml:"Enable" json:"enable"`
	Name    string `xml:"Name" json:"name"`
}

// GetTAMs returns the answering machines configured on the fritzbox.
// The fritzbox always reports five slots, the unconfigured ones are filtered out.
func (f *Freeps) GetTAMs() ([]AvmTAM, error) {
	byt, err := f.queryTR64List(tamService, "GetList", "", nil, "NewURL", "NewTAMListURL", "NewListURL")
	if err != nil {
		return nil, err
	}
	var list struct {
		Items []AvmTAM `xml:"Item"`
	}
	if err := xml.Unmarshal(byt, &list); err != nil {
		return nil, err
	}

	tams := []AvmTAM{}
	for _, item := range list.Items {
		if item.Display {
			tams = append(tams, item)
		}
	}
	return tams, nil
}

// AvmTAMMessage is one message on an answering machine. Path is relative to the fritzbox
// and needs a session id to download the recording.
type AvmTAMMessage struct {
	Index    int    `xml:"Index" json:"index"`
	Tam      int    `xml:"Tam" json:"tam"`
	Called   string `xml:"Called" json:"called"`
	Date     string `xml:"Date" json:"date"`
	Duration string `xml:"Duration" json:"duration"`
	Name     string `xml:"Name" json:"name"`
	New      bool   `xml:"New" json:"new"`
	Number   string `xml:"Number" json:"number"`
	Path     string `xml:"Path" json:"path"`
}

// GetTAMMessages returns the messages of one answering machine, newest first.
func (f *Freeps) GetTAMMessages(index int) ([]AvmTAMMessage, error) {
	byt, err := f.queryTR64List(tamService, "GetMessageList", "NewIndex", strconv.Itoa(index), "NewURL", "NewMessageListURL")
	if err != nil {
		return nil, err
	}
	var list struct {
		Messages []AvmTAMMessage `xml:"Message"`
	}
	err = xml.Unmarshal(byt, &list)
	return list.Messages, err
}

/****** DOWNLOAD *****/

// Download retrieves a file from the fritzbox web interface, e.g. a TAM recording.
// path is the relative URL as reported in the call list, e.g. "/download.lua?path=/data/tam/rec/rec.0.002".
func (f *Freeps) Download(path string) ([]byte, error) {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	dlURL := fmt.Sprintf("https://%s%s%ssid=%%s", f.conf.Address, path, sep)

	var byt []byte
	var err error
	for i := 0; i < 2; i++ {
		if f.SID == "" {
			err = f.login()
			if err != nil {
				return nil, err
			}
		}
		byt, err = f.getURL(fmt.Sprintf(dlURL, f.SID))
		if err != nil {
			err = fmt.Errorf("cannot download %v: %w (the fritzbox answers with 404 for pages the user is not allowed to access)", path, err)
			continue
		}
		// an expired session answers with the login page instead of the file
		if !bytes.HasPrefix(bytes.TrimSpace(byt), []byte("<")) {
			return byt, nil
		}
		f.SID = ""
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("download of %v returned a login page, check user rights", path)
}
