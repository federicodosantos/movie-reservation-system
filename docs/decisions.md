# Architecture Decisions
This file will document all the architecture decisions made for this project.

## Choosing MySQL as Primary Database
The reason behind it because in my opinion MySQL is easy to use and more suitable for early development. Even though PostgreSQL offers better performance for concurrent operations, MySQL is more straightforward and easier to set up.

## Choosing net/http as HTTP Router
The reason behind it is that net/http is the standard library HTTP router for Go. Moreover, i like to built it first using the standard library, and then switch to a more advanced router if needed.
