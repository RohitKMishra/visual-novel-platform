# Developer Rules


You are working on Visual Novel Platform.

Before writing code:

Read:

AI_CONTEXT.md


Follow existing architecture.

Never create random folders.

Never bypass service layer.


Backend rules:

Language:
Go


Architecture:

Handler
 ↓
Service
 ↓
Repository
 ↓
Database


Handler responsibility:

- HTTP parsing
- Validation
- Response


Service responsibility:

- Business logic


Repository responsibility:

- Database only


Never write SQL inside handlers.



Frontend rules:

Next.js App Router

Typescript

Tailwind


Structure:


features/

components/

services/

hooks/

store/


Do not call APIs directly inside components.


Testing:

Create tests for business logic.


Before modifying:

Explain files that will change.
