# OpenTaikai App

This is the main application repository for OpenTaikai.

## Prerequisites

- **Go**: Version `1.25.0` or higher is required.
- **C Compiler**: Required for SQLite3 dependencies (e.g., GCC or Clang).
- **Make**: Used for running build scripts.

## Building the Project

To build the application, simply run:

```bash
make build
```

This command will compile the code and output the executable binary (`opentakai`) into the `bin/` directory.

## Running Tests

To run all unit tests (with the race detector enabled), execute:

```bash
make test
```

Alternatively, you can run them directly using `go test`:

```bash
go test -v ./...
```

## Running the Application Locally

After a successful build, you can start the application with:

```bash
./bin/opentakai
```

Or simply use `make run` to build and run in one step.

For local development with hot-reloading, you can install [air](https://github.com/air-verse/air) and run `make dev`.

## Deployment

To deploy the binary to a target server:

1. Build the binary for your target OS/Architecture. For example, for Linux:
   ```bash
   GOOS=linux GOARCH=amd64 make build
   ```
2. Copy the resulting binary (`bin/opentakai`) to your target server.
3. Make sure the binary has execution permissions on the server:
   ```bash
   chmod +x /path/to/opentakai
   ```
4. Run the binary as a background service using a process manager like `systemd` or Supervisor.

## Contributing

We welcome contributions! If you'd like to help improve the project:

1. Fork the repository.
2. Create a new branch for your feature or bug fix (`git checkout -b feature-or-fix-name`).
3. Make your changes and ensure that all tests pass (`make test`).
4. Commit your changes and push your branch.
5. Open a Pull Request.

## License

This project is licensed under the [Apache License 2.0](LICENSE).