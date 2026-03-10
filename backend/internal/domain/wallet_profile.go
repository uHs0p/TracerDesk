package domain

type InvestigateRequest struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
}
