# Backend Rules


Language:
Go


Framework:
Gin


Database:
PostgreSQL


Architecture:


handler
  |
usecase
  |
repository


Never access database inside handlers.


Every module follows:


internal/

   auth/

      handler.go

      service.go

      repository.go

      model.go
    