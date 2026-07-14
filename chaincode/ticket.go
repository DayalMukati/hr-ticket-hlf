package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing an event ticket registry
type SmartContract struct {
	contractapi.Contract
}

// Ticket represents an event ticket record
type Ticket struct {
	TicketID string `json:"TicketID"`
	Event    string `json:"Event"`
	Holder   string `json:"Holder"`
	Status   string `json:"Status"`
}

const (
	statusValid = "VALID"
	statusUsed  = "USED"
)

// IssueTicket creates a new ticket with status "VALID".
func (s *SmartContract) IssueTicket(ctx contractapi.TransactionContextInterface, ticketID string, event string, holder string) error {
	existing, err := ctx.GetStub().GetState(ticketID)
	if err != nil {
		return fmt.Errorf("failed to read from world state: %v", err)
	}
	if existing != nil {
		return fmt.Errorf("ticket %s already exists", ticketID)
	}

	ticket := Ticket{
		TicketID: ticketID,
		Event:    event,
		Holder:   holder,
		Status:   statusValid,
	}

	bytes, err := json.Marshal(ticket)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(ticketID, bytes)
}

// GetTicket returns the ticket identified by ticketID.
func (s *SmartContract) GetTicket(ctx contractapi.TransactionContextInterface, ticketID string) (*Ticket, error) {
	data, err := ctx.GetStub().GetState(ticketID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if data == nil {
		return nil, fmt.Errorf("ticket %s does not exist", ticketID)
	}

	var ticket Ticket
	if err := json.Unmarshal(data, &ticket); err != nil {
		return nil, err
	}
	return &ticket, nil
}

// CheckInTicket sets the ticket's status to "USED".
func (s *SmartContract) CheckInTicket(ctx contractapi.TransactionContextInterface, ticketID string) error {
	ticket, err := s.GetTicket(ctx, ticketID)
	if err != nil {
		return err
	}
	if ticket.Status != statusValid {
		return fmt.Errorf("ticket %s is not VALID (current status: %s)", ticketID, ticket.Status)
	}

	ticket.Status = statusUsed

	bytes, err := json.Marshal(ticket)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(ticketID, bytes)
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
