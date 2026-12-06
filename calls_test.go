package freepslib

import (
	"encoding/xml"
	"os"
	"testing"

	"gotest.tools/v3/assert"
)

func TestCallListUnmarshal(t *testing.T) {
	byteValue, err := os.ReadFile("./_testdata/test_calllist.xml")
	assert.NilError(t, err)

	var list struct {
		Calls []AvmCall `xml:"Call"`
	}
	err = xml.Unmarshal(byteValue, &list)
	assert.NilError(t, err)
	calls := list.Calls
	assert.Equal(t, len(calls), 3)

	assert.Equal(t, calls[0].Id, 3)
	assert.Equal(t, calls[0].Type, CallIncoming)
	assert.Equal(t, calls[0].Caller, "01701234567")
	assert.Equal(t, calls[0].CalledNumber, "100")
	assert.Equal(t, calls[0].Name, "Max Mustermann")
	assert.Equal(t, calls[0].Device, "Anrufbeantworter")
	assert.Equal(t, calls[0].Date, "05.12.26 12:18")
	assert.Equal(t, calls[0].Duration, "0:01")
	assert.Equal(t, calls[0].Path, "/download.lua?path=/data/tam/rec/rec.0.002")

	assert.Equal(t, calls[2].Type, CallMissed)
	assert.Equal(t, calls[2].Path, "")
}

func TestTAMListUnmarshal(t *testing.T) {
	byteValue, err := os.ReadFile("./_testdata/test_tam_list.xml")
	assert.NilError(t, err)

	var list struct {
		Items []AvmTAM `xml:"Item"`
	}
	err = xml.Unmarshal(byteValue, &list)
	assert.NilError(t, err)
	items := list.Items
	assert.Equal(t, len(items), 5)

	configured := []AvmTAM{}
	for _, item := range items {
		if item.Display {
			configured = append(configured, item)
		}
	}
	assert.Equal(t, len(configured), 1)
	assert.Equal(t, configured[0].Index, 0)
	assert.Equal(t, configured[0].Name, "Anrufbeantworter")
	assert.Equal(t, configured[0].Enable, true)
}

func TestTAMMessageListUnmarshal(t *testing.T) {
	byteValue, err := os.ReadFile("./_testdata/test_tam_messages.xml")
	assert.NilError(t, err)

	var list struct {
		Messages []AvmTAMMessage `xml:"Message"`
	}
	err = xml.Unmarshal(byteValue, &list)
	assert.NilError(t, err)
	messages := list.Messages
	assert.Equal(t, len(messages), 3)

	assert.Equal(t, messages[0].Index, 2)
	assert.Equal(t, messages[0].Tam, 0)
	assert.Equal(t, messages[0].Number, "01701234567")
	assert.Equal(t, messages[0].Called, "100")
	assert.Equal(t, messages[0].Name, "Max Mustermann")
	assert.Equal(t, messages[0].Date, "05.12.26 12:18")
	assert.Equal(t, messages[0].Duration, "0:01")
	assert.Equal(t, messages[0].New, true)
	assert.Equal(t, messages[0].Path, "/download.lua?path=/data/tam/rec/rec.0.002")

	assert.Equal(t, messages[2].Index, 0)
	assert.Equal(t, messages[2].New, false)
}
