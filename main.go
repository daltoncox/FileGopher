package main

import (
	"embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed frontend/dist
var embeddedFiles embed.FS

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "<unable-to-detect>"
	}

	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}

	return "<unable-to-detect>"
}

func main() {
	// Parse command-line flags manually
	port := "8080"
	dir := "."

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Handle help flags
		if arg == "-h" || arg == "--help" {
			fmt.Println("Usage: filegopher [options]")
			fmt.Println("\nOptions:")
			fmt.Println("  -d, --dir <path>     Directory to serve files from (default: current directory)")
			fmt.Println("  -p, --port <number>  Port to run the server on (default: 8080)")
			fmt.Println("  -h, --help           Show this help message")
			os.Exit(0)
		}

		// Handle port flags
		if arg == "-p" || arg == "--port" {
			if i+1 < len(args) {
				port = args[i+1]
				i++
			} else {
				log.Fatalf("Error: %s requires a value", arg)
			}
			continue
		}

		// Handle dir flags
		if arg == "-d" || arg == "--dir" {
			if i+1 < len(args) {
				dir = args[i+1]
				i++
			} else {
				log.Fatalf("Error: %s requires a value", arg)
			}
			continue
		}

		// Handle combined short flags or unknown flags
		if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") {
			log.Fatalf("Error: unknown flag: %s\nRun with --help for usage information", arg)
		}

		if strings.HasPrefix(arg, "--") {
			log.Fatalf("Error: unknown flag: %s\nRun with --help for usage information", arg)
		}
	}

	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// Setup routes
	setupRoutes(router, dir)

	// Get local IP address for display
	localIP := getLocalIP()
	fmt.Printf("Starting FileGopher server...\n")
	fmt.Printf("Serving files from: %s\n", dir)
	fmt.Printf("Local: http://localhost:%s\n", port)
	fmt.Printf("Network: http://%s:%s\n", localIP, port)

	// Start server
	if err := router.Run("0.0.0.0:" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRoutes(router *gin.Engine, serveDir string) {
	// API endpoint to list directory contents
	router.GET("/api/browse", func(c *gin.Context) {
		path := c.Query("path")

		// Get absolute path of serve directory
		absServeDir, _ := filepath.Abs(serveDir)

		// Build the full path - if path is empty, use serve dir, otherwise join with serve dir
		var absPath string
		if path == "" {
			absPath = absServeDir
		} else {
			// Join the relative path with the serve directory
			absPath = filepath.Join(absServeDir, path)
		}

		// Clean the path to resolve any .. or . segments
		absPath = filepath.Clean(absPath)

		// Security check: ensure the resolved path is within serveDir
		relPath, err := filepath.Rel(absServeDir, absPath)
		if err != nil || (relPath != "." && relPath != "" && (relPath[0] == '.' && relPath[1] == '.')) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}

		entries, err := os.ReadDir(absPath)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Directory not found"})
			return
		}

		var files []map[string]interface{}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			files = append(files, map[string]interface{}{
				"name":    entry.Name(),
				"isDir":   entry.IsDir(),
				"size":    info.Size(),
				"modTime": info.ModTime(),
			})
		}

		// Sort files: directories first, then files, both alphabetically
		sort.Slice(files, func(i, j int) bool {
			iIsDir := files[i]["isDir"].(bool)
			jIsDir := files[j]["isDir"].(bool)
			
			// If one is a directory and the other isn't, directory comes first
			if iIsDir != jIsDir {
				return iIsDir
			}
			
			// Both are the same type, sort alphabetically by name
			return files[i]["name"].(string) < files[j]["name"].(string)
		})

		// Return relative path instead of absolute path
		displayPath := relPath
		if displayPath == "." {
			displayPath = ""
		}

		c.JSON(http.StatusOK, gin.H{
			"path":  displayPath,
			"files": files,
		})
	})

	// Endpoint to download/serve files
	router.GET("/api/download/*filepath", func(c *gin.Context) {
		requestedPath := c.Param("filepath")
		if requestedPath == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file specified"})
			return
		}

		// Remove leading slash
		if requestedPath[0] == '/' {
			requestedPath = requestedPath[1:]
		}

		fullPath := filepath.Join(serveDir, requestedPath)

		// Security check: ensure the resolved path is within serveDir
		absFullPath, err := filepath.Abs(fullPath)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path"})
			return
		}

		absServeDir, _ := filepath.Abs(serveDir)
		relPath, err := filepath.Rel(absServeDir, absFullPath)
		if err != nil || (relPath != "." && relPath != "" && relPath[0] == '.') {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return
		}

		// Check if file exists
		info, err := os.Stat(absFullPath)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}

		if info.IsDir() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot download directory"})
			return
		}

		// Force download by setting Content-Disposition header
		filename := filepath.Base(absFullPath)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
		c.File(absFullPath)
	})

	// Serve embedded frontend static files
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// Don't serve API routes here
		if len(path) >= 4 && path[:4] == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
			return
		}

		// Default to index.html for root and any non-file paths (SPA routing)
		if path == "/" {
			path = "/index.html"
		}

		// Try to serve from embedded files
		embeddedPath := "frontend/dist" + path
		if data, err := embeddedFiles.ReadFile(embeddedPath); err == nil {
			c.Data(http.StatusOK, getContentType(path), data)
			return
		}

		// If file not found and not an API route, serve index.html for SPA routing
		if data, err := embeddedFiles.ReadFile("frontend/dist/index.html"); err == nil {
			c.Data(http.StatusOK, "text/html", data)
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	})
}

func getContentType(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".html":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".json":
		return "application/json"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}
