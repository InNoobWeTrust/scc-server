#!/bin/bash

# Script to build, run, and use scc-server for code analysis
# Usage: ./analyze_code.sh [file_path]
# If no file_path provided, enters interactive mode

set -e  # Exit on any error

# Change to the script's directory
cd "$(dirname "$0")"

# Function to build the server from fresh state
build_server() {
    if [[ ! -f go.mod ]]; then
        echo "Initializing Go module..."
        go mod init server
    else
        echo "Go module already exists, skipping init."
    fi
    echo "Fetching dependencies..."
    go mod tidy
    echo "Building server..."
    go build -o server main.go
    echo "Build complete."
}

# Function to start the server
start_server() {
    echo "Starting server on port 8080..."
    ./server &
    SERVER_PID=$!
    echo "Server started with PID: $SERVER_PID"
    # Wait a bit for server to start
    sleep 3
    # Check if server is responding
    if ! curl -s http://localhost:8080/stats -X POST -F "file=@/dev/null" > /dev/null 2>&1; then
        echo "Server failed to start or is not responding."
        kill $SERVER_PID 2>/dev/null || true
        exit 1
    fi
}

# Function to analyze a file
analyze_file() {
    local file="$1"
    if [[ ! -f "$file" ]]; then
        echo "Error: File '$file' does not exist."
        return 1
    fi

    echo "Analyzing file: $file"
    local param
    if [[ "$file" == *.zip ]]; then
        param="zipfile"
    else
        param="file"
    fi

    # Upload and get JSON
    if curl -s -X POST -F "$param=@$file" http://localhost:8080/stats -o stats.json; then
        echo "Analysis complete. JSON saved to stats.json"
        
        # Convert JSON to CSV
        jq -r '["filename","language","total_lines","code_lines","comment_lines","blank_lines","weighted_complexity"], (.[] | [.filename, .language, .total_lines, .code_lines, .comment_lines, .blank_lines, .weighted_complexity]) | @csv' stats.json > stats.csv
        echo "CSV saved to stats.csv"
    else
        echo "Error: Failed to analyze file."
        return 1
    fi
}

# Function for interactive mode
interactive_mode() {
    echo "Entering interactive mode. Type 'exit' to quit."
    while true; do
        read -p "Enter file path: " file
        if [[ "$file" == "exit" ]]; then
            break
        fi
        analyze_file "$file"
    done
}

# Main script
build_server
start_server

if [[ $# -eq 0 ]]; then
    interactive_mode
else
    analyze_file "$1"
fi

# Clean up: kill the server
echo "Stopping server..."
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true
echo "Server stopped."