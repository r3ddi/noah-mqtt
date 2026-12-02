package homeassistant

type DeviceInfo struct {
	SerialNumber          string
	Model                 string
	Version               string
	Alias                 string
	StateTopic            string
	ParameterStateTopic   string
	ParameterCommandTopic string
	Batteries             []BatteryInfo
	PvInputs              []PvInfo
}

type PvInfo struct {
	Alias      string
	StateTopic string
}

type BatteryInfo struct {
	Alias      string
	StateTopic string
}
