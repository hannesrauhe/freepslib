package freepslib

import (
	"strconv"
)

const tamService = "X_AVM-DE_TAM"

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

	items, err := decodeRepeated[AvmTAM](byt, "Item")
	if err != nil {
		return nil, err
	}

	tams := []AvmTAM{}
	for _, item := range items {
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

func parseTAMMessageList(byt []byte) ([]AvmTAMMessage, error) {
	return decodeRepeated[AvmTAMMessage](byt, "Message")
}

// GetTAMMessages returns the messages of one answering machine, newest first.
func (f *Freeps) GetTAMMessages(index int) ([]AvmTAMMessage, error) {
	byt, err := f.queryTR64List(tamService, "GetMessageList", "NewIndex", strconv.Itoa(index), "NewURL", "NewMessageListURL")
	if err != nil {
		return nil, err
	}
	return parseTAMMessageList(byt)
}
