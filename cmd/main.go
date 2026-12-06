package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/hannesrauhe/freepslib"
)

// just a stub for manual testing
func main() {
	var freepsConfig freepslib.FBconfig
	flag.StringVar(&freepsConfig.Address, "h", "fritz.box", "Address of your FritzBox")
	flag.StringVar(&freepsConfig.Password, "p", "", "Password")
	flag.StringVar(&freepsConfig.User, "u", "", "User")
	freepsConfig.Verbose = true

	service := flag.String("s", "Hosts", "Service to call")
	action := flag.String("a", "X_AVM-DE_GetSpecificHostEntryByIP", "Action to call")
	argumentName := flag.String("k", "NewIPAddress", "Argument name")
	argumentValue := flag.String("v", "192.168.10.1", "Argument value")
	tamIndex := flag.Int("i", 0, "Index of the answering machine")
	dlPath := flag.String("d", "", "Path to download, e.g. /download.lua?path=/data/tam/rec/rec.0.002")
	dlFile := flag.String("o", "rec.au", "File to write the download to")

	mode := flag.String("m", "call", "Mode: call, getsvc, getactions, getarguments, deviceList, calls, tams, tammessages, download")

	flag.Parse()

	fl, err := freepslib.NewFreepsLib(&freepsConfig)
	if err != nil {
		fmt.Println(err)
		return
	}
	switch *mode {
	case "call":
		x, err := fl.CallUpnpActionWithArgument(*service, *action, *argumentName, *argumentValue)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(x)
	case "getsvc":
		x, err := fl.GetUpnpServices()
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(x)
	case "getactions":
		x, err := fl.GetUpnpServiceActions(*service)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(x)
	case "getarguments":
		x, err := fl.GetUpnpServiceActionArguments(*service, *action)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(x)
	case "devicelist":
		x, err := fl.GetDeviceList()
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, d := range x.Device {
			json, _ := json.Marshal(d)
			fmt.Println(string(json))
		}
	case "calls":
		x, err := fl.GetCalls()
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, c := range x {
			json, _ := json.Marshal(c)
			fmt.Println(string(json))
		}
	case "tams":
		x, err := fl.GetTAMs()
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, t := range x {
			json, _ := json.Marshal(t)
			fmt.Println(string(json))
		}
	case "tammessages":
		x, err := fl.GetTAMMessages(*tamIndex)
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, m := range x {
			json, _ := json.Marshal(m)
			fmt.Println(string(json))
		}
	case "download":
		byt, err := fl.Download(*dlPath)
		if err != nil {
			fmt.Println(err)
			return
		}
		err = os.WriteFile(*dlFile, byt, 0644)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("wrote %v bytes to %v\n", len(byt), *dlFile)
	}
}
