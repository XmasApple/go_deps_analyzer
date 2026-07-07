package types

type DepInfo struct {
	Path        string `json:"Path"`
	Version     string `json:"Version"`
	Latest      string `json:"Latest"`
	Indirect    bool   `json:"Indirect"`
	UpdateAvail bool   `json:"UpdateAvail"`
	UpdateTime  string `json:"UpdateTime"`
}

type ModuleInfo struct {
	Name      string
	GoVersion string
	Deps      []DepInfo
}
