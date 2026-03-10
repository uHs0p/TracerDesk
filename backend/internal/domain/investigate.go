package domain

type InvestigateLiteRequest struct {
	Address  string         `json:"address"`
	Chain    string         `json:"chain"`
	Features map[string]any `json:"features"`
}

type InvestigateLiteResponse struct {
	Wallet struct {
		Address string `json:"address"`
		Chain   string `json:"chain"`
	} `json:"wallet"`
	MLResult       map[string]any `json:"ml_result"`
	InvestigatedAt string         `json:"investigated_at"`
}
