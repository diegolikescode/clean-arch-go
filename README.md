# DOCS

## About the project
- Stack: Go 1.25 with Fiber, SQLite3 in-memory database, and slog for structured logging.
- Data Handling: on startup the data from ``data/seed.csv`` is loaded into SQLite, but only if ``data/items.db`` doesn't exist.
- Testing: mainly using table-driven unit tests to cover edge cases and error prone code.
- Logging: done with ``slog`` from Go standard library.

## API Design and Setup
- API Design: ``/api/v1/items?ids=1,2,3``. Without the query param ``ids`` it returns 30 random items (query and comments in the file ``queries.go``); with the ``ids`` it will search for each **valid** id.
- Setup: ``make`` will run the API with ``go run`` (and download deps). ``make test`` will run all tests with ``go test``. There's also a ``docker-compose.yml`` that can be used with ``make downup``

## About the Code
- Overall Architecture: the code follows Clean Architecture, having clear separation of concerns across layers.
- Patterns:
  - Repository for handling database ops.
  - Dependency Injection (and dependency inversion) to keep things organized and scalable. The injection is being done with ``uber-go/fx``.
  - Singleton for the logger and database connection

## Request example (with cURL)

- without query params: ``curl --request GET --url http://localhost:8080/api/v1/items``
- with query params: ``curl --request GET --url 'http://localhost:8080/api/v1/items?ids=1,2,5,10,10,2,3030,50,51'``


## The Problem: Item Comparison (with GO)

### Objective
Build a simplified backend API that supplies product details for use in an item comparison feature. Your implementation should follow established backend best practices, providing clear and efficient endpoints to retrieve the required data for product comparisons.

### Requirements
Backend: API Development
API Endpoint:
  - Build a basic RESTful API that returns details for multiple items to be compared.
  - The API should provide fields such as product name, image URL, description, price, rating, and specifications.
  - Include basic error handling and inline comments to explain your logic.
Stack:
  - You can use any backend technology or framework of your choice.
  - Simulate data persistence using local JSON/CSV files or an in-memory database (e.g., SQLite, H2 Database) to represent the inventory. A real database is not required.

### Non-functional requirements
Special consideration will be given to good practices in error handling, documentation, testing, and any other relevant non-functional aspects you choose to demonstrate.

### Documentation & strategic overview
Please include a brief README or Diagram (optional) that explains your API design, main endpoints, setup instructions, and any key architectural decisions you made during development.
