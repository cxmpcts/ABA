package main

const defenderPolicyRoot = `HKLM\SOFTWARE\Policies\Microsoft\Windows Defender`

var defenderPolicies = []struct{ path, name string }{
	{defenderPolicyRoot, "DisableAntiSpyware"},
	{defenderPolicyRoot, "DisableRoutinelyTakingAction"},
	{defenderPolicyRoot + `\Real-Time Protection`, "DisableRealtimeMonitoring"},
	{defenderPolicyRoot + `\Real-Time Protection`, "DisableOnAccessProtection"},
	{defenderPolicyRoot + `\Real-Time Protection`, "DisableBehaviorMonitoring"},
	{defenderPolicyRoot + `\Real-Time Protection`, "DisableScanOnRealtimeEnable"},
}

func defenderArgs(index int, disable bool) []string {
	value := "0"
	if disable {
		value = "1"
	}
	p := defenderPolicies[index]
	return []string{"add", p.path, "/v", p.name, "/t", "REG_DWORD", "/d", value, "/f"}
}
