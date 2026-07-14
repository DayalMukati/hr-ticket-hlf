# hr-ticket-hlf

Solution repository for the **Event Ticket Registry** Hyperledger Fabric chaincode
challenge (NPCI / HackerRank, Basic).

Standard Fabric **test-network** plus a chaincode skeleton at
[`chaincode/ticket.go`](chaincode/ticket.go). Cloned into the candidate's
environment by the HackerRank Setup Script (via [`setup.sh`](setup.sh)).

## Candidate task
1. Implement the functions in `chaincode/ticket.go`.
2. Deploy: `cd test-network && ./network.sh deployCC -ccn ticketcc -ccp ../chaincode -ccl go`
3. Issue t1 (Concert, Alice), then check it in.

---

Authored by **Dayal Mukati** — [dayalmukati.com](https://dayalmukati.com)
