package main

type KPI struct {
	LabelKey string `json:"label_key"`
	Value    string `json:"value"`
}
type Item struct {
	Label  string  `json:"label"`
	TagKey string  `json:"tag_key"`
	Value  string  `json:"value"`
	Note   string  `json:"note"`
	Pct    float64 `json:"pct"`
}
type Result struct {
	KPIs     []KPI    `json:"kpis"`
	Items    []Item   `json:"items"`
	Actions  []string `json:"actions"`
	Document string   `json:"document,omitempty"`
	Summary  string   `json:"summary"`
	Details  any      `json:"details,omitempty"`
}
type ChartItem struct {
	Label string
	Value float64
	Text  string
}
