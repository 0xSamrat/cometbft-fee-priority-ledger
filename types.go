package main

type Transfer struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    uint64 `json:"amount"`
	Fee       uint64 `json:"fee"`
	Nonce     uint64 `json:"nonce"`
	Signature string `json:"signature"` // hex-encoded
}

type FeeReward struct {
	Recipient string `json:"recipient"`
	TotalFees uint64 `json:"total_fees"`
}
