#!/bin/bash
# Advanced TODO TUI - Unix/Linux/Mac Quick Start

echo "Building TODO TUI Application..."
go build -o todo-tui

if [ $? -eq 0 ]; then
    echo "Build successful! Launching..."
    ./todo-tui
else
    echo "Build failed! Make sure Go is installed."
    exit 1
fi
