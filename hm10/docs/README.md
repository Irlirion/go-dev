# Swagger

The Swagger 2.0 contract is embedded into the executable.
Regenerate the contract from Go annotations by running `make swagger` in hm10.
The command uses a pinned swaggo CLI and writes docs/swagger.json.

Open http://localhost:8080/swagger/index.html for Swagger UI or
http://localhost:8080/swagger/openapi.json for the raw specification.

Swagger UI assets are embedded via swaggo/files/v2. After building, the server and documentation work without internet access.
