# Civic Compliance Proof of Concept
Architectural proof and foundation for a CRDT-based synchronizing personal data system with a central authoritative merge point that remains in compliance with local municipal rules.

## Features
- API built using Go Language
- Conflict-free Replicated Data Type foundation for synchronizing data with a central authority
- Local-first model encrypts sensitive fields before sending them to a central authority

## Documentation
### How to Start the Server
Run the following from the terminal in the root directory:
`go run ./web` 

### Endpoints
> GET    /residents              --> `main.listResidentsJSON`

> GET    /residents/:id          --> `main.getResidentJSON`

> POST   /sync/resident/:id        --> `main.pushHandler`

> GET    /sync/resident/:id        --> `main.pullHandler`

## Umoja (Unity)

> To strive for and maintain unity in the *family*, *community*, *nation*, and *[human] race*.

### Vocabulary

**Community** the network of relationships between stakeholders

**Company** a commercial business located at a property in the community.

**Family** a group of people related to one another by blood or marriage

**Nation** allegiences to organizations, individuals, or commonwealths.

**Person** a resident, owner, or visitor of a community that is a member of the human race.

**Property** a parcel of land that is zoned for a use and possibly occupied in a community.

**Stakeholder** a person, property, or company with an interest or concern in the success of a community.


## Encryption Key
> **UMOJA_KEY**: `cf8524445a7444dcaf98555592c1fb32dc500941f803e6c827649134dbfd13fe`