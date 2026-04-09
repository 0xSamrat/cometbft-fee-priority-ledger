package main

import (
	"bytes"
	"crypto/sha256"
	"slices"
)

type Account struct {
	Balance uint64 `json:"balance"`
	Nonce   uint64 `json:"nonce"`
}

type State struct {
	Accounts map[string]Account `json:"accounts"`
}

func NewState() *State {
	return &State{
		Accounts: make(map[string]Account),
	}
}

func (s *State) GetAccount(addr string) (Account, bool) {
	account, exists := s.Accounts[addr]
	return account, exists
}

func (s *State) SetAccount(addr string, account Account) {
	s.Accounts[addr] = account
}

func (s *State) Clone() *State {
	clone := NewState()
	for addr, acccount := range s.Accounts {
		clone.Accounts[addr] = acccount
	}
	return clone
}

func (s *State) Hash() []byte {

	addresses := make([]string, 0, len(s.Accounts))
	for addr := range s.Accounts {
		addresses = append(addresses, addr)
	}

	slices.Sort(addresses)
	var buf bytes.Buffer
	buf.Grow(len(addresses) * 32) // Assuming each address will be represented by 32 bytes

	for _, addr := range addresses {
		account := s.Accounts[addr]
		buf.WriteString(addr + ":" + string(account.Balance) + ":" + string(account.Nonce))
	}

	hash := sha256.Sum256(buf.Bytes())

	return hash[:]
}
