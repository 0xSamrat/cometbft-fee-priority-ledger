package main

import (
	"encoding/json"
	"errors"
)

const (
	TxTypeTransfer  byte = 0x01
	TxTypeFeeReward byte = 0x02
)

type Tx interface {
	TxType() byte
}

func (t Transfer) TxType() byte {
	return TxTypeTransfer
}

func (f FeeReward) TxType() byte {
	return TxTypeFeeReward
}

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

func EncodeTx(tx Tx) ([]byte, error) {

	data, err := json.Marshal(tx)
	if err != nil {
		return nil, err
	}

	return append([]byte{tx.TxType()}, data...), nil

}

func DecodeTx(data []byte) (Tx, error) {
	if len(data) == 0 {
		return nil, errors.New("invalid tx data") // right — import "errors"
	}

	prefix := data[0]
	payload := data[1:]

	switch prefix {
	case TxTypeTransfer:
		var transfer Transfer
		if err := json.Unmarshal(payload, &transfer); err != nil {
			return nil, err
		}
		return transfer, nil
	case TxTypeFeeReward:
		var feeReward FeeReward
		if err := json.Unmarshal(payload, &feeReward); err != nil {
			return nil, err
		}
		return feeReward, nil
	default:
		return nil, errors.New("unknown tx type")
	}

}
