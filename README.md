# SCC Server

A simple HTTP server written in Go that analyzes code statistics using the [SCC (Source Code Counter)](https://github.com/boyter/scc) tool. It accepts uploaded zip files or single code files via multipart form data and returns detailed statistics in JSON format, including lines of code, comments, blanks, and more for each file and language.

## Features

- **File Upload Support**: Accepts zip archives or individual files for analysis.
- **Comprehensive Stats**: Provides per-file and per-language statistics (total lines, code lines, comment lines, blank lines, weighted complexity).
- **JSON Output**: Returns results in a structured JSON format.
- **Docker Ready**: Includes a Dockerfile for easy containerization.
- **Secure Extraction**: Safely extracts zip files with ZipSlip vulnerability protection.

## Prerequisites

- Go 1.25 or later (for building from source).
- Docker (optional, for running in a container).

## Installation

### Option 1: Build from Source

1. Clone or download the repository.
2. Navigate to the project directory:
   ```bash
   cd scc-server
   ```
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Build the server:
   ```bash
   go build -o server main.go
   ```

### Option 2: Using Docker

1. Build the Docker image:
   ```bash
   docker build -t scc-server .
   ```

## Usage

### Running the Server

#### From Binary

Run the compiled binary:
```bash
./server
```
The server will start on port 8080 by default. You can set a custom port using the `PORT` environment variable:
```bash
PORT=3000 ./server
```

#### Using Docker

Run the container:
```bash
docker run -p 8080:8080 scc-server
```
To set a custom port:
```bash
docker run -e PORT=3000 -p 3000:3000 scc-server
```

### API Endpoint

- **Endpoint**: `POST /stats`
- **Content-Type**: `multipart/form-data`
- **Parameters**:
  - `zipfile`: A zip archive containing source code files.
  - `file`: A single source code file (alternative to `zipfile`).
- **Response**: JSON array of code statistics.

#### Example Request (using curl)

Upload a zip file:
```bash
curl -X POST -F "zipfile=@path/to/your/code.zip" http://localhost:8080/stats
```

Upload a single file:
```bash
curl -X POST -F "file=@path/to/your/file.go" http://localhost:8080/stats
```

#### Response Format

The response is a JSON array of objects, each representing statistics for a file or language summary:

```json
[
  {
    "filename": "main.go",
    "language": "Go",
    "total_lines": 150,
    "code_lines": 120,
    "comment_lines": 20,
    "blank_lines": 10,
    "weighted_complexity": 15.5
  },
  {
    "filename": "Go Summary",
    "language": "Go",
    "total_lines": 150,
    "code_lines": 120,
    "comment_lines": 20,
    "blank_lines": 10,
    "weighted_complexity": 15.5
  }
]
```

- `filename`: The relative path of the file or "Language Summary" for aggregated stats.
- `language`: Detected programming language.
- `total_lines`: Total number of lines.
- `code_lines`: Lines containing code.
- `comment_lines`: Lines with comments.
- `blank_lines`: Empty lines.
- `weighted_complexity`: Complexity metric (if applicable).

### Error Handling

- Returns HTTP 400 for invalid requests (e.g., no file uploaded, extraction errors).
- Returns HTTP 404 if no code files are found in the upload.
- Returns HTTP 500 for internal server errors (e.g., SCC processing failures).

## Examples

### Analyzing a Zip File

1. Prepare a zip file containing your source code (e.g., `codebase.zip`).
2. Upload it:
   ```bash
   curl -X POST -F "zipfile=@codebase.zip" http://localhost:8080/stats | jq .
   ```
3. View the JSON output with detailed stats.

### Analyzing a Single File

```bash
curl -X POST -F "file=@main.go" http://localhost:8080/stats | jq .
```

## Development

- **Dependencies**: Managed via `go.mod`. The main dependency is `github.com/boyter/scc/v3`.
- **Building**: Use `go build` as described.
- **Testing**: No tests are included in this version; consider adding unit tests for handlers.

## Contributing

1. Fork the repository.
2. Create a feature branch.
3. Make your changes.
4. Submit a pull request.

## License

This project is open-source. Please check the license file if available.

## Notes

- The server processes uploads in temporary directories, which are cleaned up after analysis.
- Large uploads may require adjusting the server's multipart form limits or increasing timeout.
- SCC supports many programming languages; refer to its documentation for details.
