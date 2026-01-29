# FileGopher

A lightweight, modern file server for sharing files on your local network. Built with Go and React, FileGopher provides a clean web interface for browsing and downloading files from any directory on your computer.

## Features

- 🚀 **Fast & Lightweight** - Single binary with embedded frontend
- 🌐 **Network Accessible** - Share files across your local network
- 🔒 **Secure** - Path traversal protection prevents access outside the served directory
- 💾 **Direct Downloads** - All files download directly, no in-browser previews
- 📱 **Modern UI** - Clean Material-UI interface that works on all devices
- 🗂️ **Directory Browsing** - Navigate through folders with breadcrumb navigation
- 📊 **File Details** - View file sizes and modification times

## Installation

### Prerequisites

- Go 1.21 or higher
- Bun (for building the frontend)

### Building from Source

```bash
# Clone the repository
git clone <repository-url>
cd FileGopher

# Build the frontend
cd frontend
bun install
bun run build
cd ..

# Build the Go binary
go build -o filegopher

# The binary is now ready to use
./filegopher
```

## Usage

### Basic Usage

Serve the current directory on the default port (8080):

```bash
./filegopher
```

Then open your browser to `http://localhost:8080`

### Command-Line Options

```bash
# Serve a specific directory
./filegopher -d /path/to/files

# Use a custom port
./filegopher -p 3000

# Combine options
./filegopher -d ~/Documents -p 8888
```

### Available Flags

- `-d, --dir` - Directory to serve files from (default: current directory)
- `-p, --port` - Port to run the server on (default: 8080)

### Network Access

FileGopher binds to `0.0.0.0` by default, making it accessible from any device on your local network. When you start the server, it will automatically detect and display your local IP address:

```
Starting FileGopher server...
Serving files from: /path/to/directory
Local: http://localhost:8080
Network: http://192.168.1.100:8080
```

Simply share the Network URL with other devices on your network to give them access.

## API Endpoints

FileGopher exposes a simple REST API:

### Browse Directory

```
GET /api/browse?path=<relative-path>
```

Returns a JSON response with the directory contents:

```json
{
  "path": "docs/images",
  "files": [
    {
      "name": "photo.jpg",
      "isDir": false,
      "size": 1024000,
      "modTime": "2026-01-28T10:30:00Z"
    }
  ]
}
```

### Download File

```
GET /api/download/<relative-path>
```

Downloads the specified file with `Content-Disposition: attachment` header to force download.

## Security

- **Path Traversal Protection**: The server validates all paths to ensure users cannot access files outside the served directory
- **Relative Paths Only**: All paths are displayed and handled relative to the served directory
- **No Directory Listing Outside Root**: Users cannot navigate to parent directories

## Technology Stack

### Backend

- **Go** - Fast, compiled language with excellent concurrency
- **Gin** - High-performance HTTP web framework
- **embed** - Embeds the frontend directly into the binary

### Frontend

- **React** - Modern UI library
- **Material-UI (MUI)** - Beautiful, accessible component library
- **Bun** - Fast JavaScript runtime and bundler

## Development

### Project Structure

```
FileGopher/
├── main.go              # Go server with embedded frontend
├── go.mod               # Go dependencies
├── frontend/            # React frontend
│   ├── src/
│   │   ├── App.tsx      # Main React component
│   │   ├── index.html   # HTML entry point
│   │   ├── index.css    # Global styles
│   │   └── frontend.tsx # React renderer
│   ├── package.json     # Node dependencies
│   └── dist/            # Built frontend (embedded)
└── README.md
```

### Frontend Development

```bash
cd frontend

# Install dependencies
bun install

# Start development server
bun run dev
```

### Backend Development

```bash
# Run with hot reload (requires frontend to be built first)
go run main.go

# Build binary
go build -o filegopher
```

## License

MIT License - See LICENSE file for details

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
