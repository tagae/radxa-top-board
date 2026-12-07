// Package fan controls the fan of the SATA HAT from the drive temperatures.
//
// Speeds are expressed as PWM duty cycles, where lower means faster: 0 is
// full speed and 1 is off.
package fan

// Config sets how drive temperatures translate into fan speed.
type Config struct {
	OffTemp      int `ini:"off-temp"`
	FullTemp     int `ini:"full-temp"`
	PollInterval int `ini:"poll-interval"`
}

// TempDC maps a temperature to a duty cycle. Fan speed ramps linearly from
// 0% at off-temp to 100% at full-temp.
func (c Config) TempDC(temp float64) float64 {
	off, full := float64(c.OffTemp), float64(c.FullTemp)
	if temp >= full {
		return 0
	}
	if temp <= off {
		return 1
	}
	return 1 - (temp-off)/(full-off)
}

// DrivesDC returns the duty cycle for disks, given the temperatures that
// could be read from them. The hottest drive decides. The fan runs at full
// speed when there are drives but no temperature could be read.
func (c Config) DrivesDC(disks []string, temps map[string]float64) float64 {
	if len(disks) == 0 {
		return 1
	}
	hottest, ok := Hottest(temps)
	if !ok {
		return 0
	}
	return c.TempDC(hottest)
}

// DutyCycle returns the duty cycle for setting. A manual setting gives way to
// full speed when a drive is at full-temp or hotter, or when there are drives
// but no temperature could be read.
func (c Config) DutyCycle(setting Setting, disks []string, temps map[string]float64) float64 {
	auto := c.DrivesDC(disks, temps)
	// The automatic duty cycle is 0, full speed, exactly in those two cases.
	if !setting.Manual || auto == 0 {
		return auto
	}
	return 1 - float64(setting.Speed)/100
}

// Hottest returns the highest of temps, if there is any.
func Hottest(temps map[string]float64) (hottest float64, ok bool) {
	for _, t := range temps {
		hottest = max(hottest, t)
	}
	return hottest, len(temps) > 0
}
