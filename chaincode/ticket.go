package main

import (
	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing an event ticket registry
type SmartContract struct {
	contractapi.Contract
}

// Ticket represents an event ticket record
type Ticket struct {
	TicketID string `json:"TicketID"` // unique ticket id, e.g. "t1"
	Event    string `json:"Event"`    // event name
	Holder   string `json:"Holder"`   // ticket holder name
	Status   string `json:"Status"`   // VALID | USED
}

// IssueTicket creates a new ticket with status "VALID".
// It must fail if a ticket with the same ticketID already exists.
func (s *SmartContract) IssueTicket(ctx contractapi.TransactionContextInterface, ticketID string, event string, holder string) error {

	return nil
}

// GetTicket returns the ticket identified by ticketID.
// It must fail if the ticket does not exist.
func (s *SmartContract) GetTicket(ctx contractapi.TransactionContextInterface, ticketID string) (*Ticket, error) {

	return nil, nil
}

// CheckInTicket sets the ticket's status to "USED".
// It must fail if the ticket does not exist or is not currently VALID.
func (s *SmartContract) CheckInTicket(ctx contractapi.TransactionContextInterface, ticketID string) error {

	return nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		panic("Error creating ticket chaincode: " + err.Error())
	}

	if err := chaincode.Start(); err != nil {
		panic("Error starting ticket chaincode: " + err.Error())
	}
}
