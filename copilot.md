# FileGopher - Copilot Context

## Project Overview

FileGopher is a network file server that allows users to share files from any directory on their computer through a web interface. It combines a Go backend with an embedded React frontend into a single binary.

## Architecture

### Backend (Go + Gin)

The backend is a single `main.go` file that:

1. Embeds the compiled React frontend using `//go:embed frontend/dist`
2. Serves files from a user-specified directory
3. Provides REST API endpoints for browsing and downloading
4. Includes security checks to prevent directory traversal attacks

**Key Components:**

- **main()** - Parses command-line flags, sets up Gin router, starts server on 0.0.0.0
- **setupRoutes()** - Configures API endpoints and static file serving
- **getContentType()** - Determines MIME types for static files

**Security Features:**

- All paths are resolved relative to the served directory
- `filepath.Clean()` removes any `..` segments
- Validates that resolved paths stay within serve directory
- Returns relative paths to frontend (hides absolute file system structure)

### Frontend (React + Material-UI)

The frontend is a single-page application built with React and Material-UI:

**Main Component: App.tsx**

- Fetches directory listings from `/api/browse`
- Displays files and folders with icons
- Breadcrumb navigation for easy traversal
- Downloads files via `/api/download`
- Shows file metadata (size, modification time)

**State Management:**

- `currentPath` - Current relative path being viewed
- `files` - Array of files/folders in current directory
- `loading` - Loading state for API calls
- `error` - Error messages

**Key Functions:**

- `loadDirectory(path)` - Fetches directory contents from API
- `handleItemClick(item)` - Navigates to folder or downloads file
- `handleBreadcrumbClick(index)` - Navigates to parent directories

## API Endpoints

### GET /api/browse

- **Query Params**: `path` (optional, relative path)
- **Returns**: JSON with `path` (relative) and `files` array
- **Security**: Validates path is within serve directory

### GET /api/download/\*filepath

- **Path Param**: Relative file path
- **Returns**: File with `Content-Disposition: attachment` header
- **Security**: Validates path, prevents directory downloads

### GET /\* (NoRoute)

- Serves embedded frontend static files
- Falls back to `index.html` for SPA routing
- Protects `/api/*` routes from fallback

## Build Process

### Frontend Build

1. Bun bundles React app from `src/index.html`
2. Output to `frontend/dist/`
3. Includes all static assets (JS, CSS, HTML)

### Backend Build

1. `//go:embed frontend/dist` directive embeds entire dist folder
2. `go build` compiles into single binary
3. Binary contains both server and frontend

## Development Patterns

### Path Handling

- **Frontend**: Always uses relative paths (no leading slash)
- **Backend**: Joins relative paths with serve directory using `filepath.Join()`
- **Display**: Shows only relative paths to user (never absolute)

### Error Handling

- Backend returns JSON error responses with descriptive messages
- Frontend displays errors in Material-UI components
- Security errors return 403 Forbidden

### File Downloads

- Uses `Content-Disposition: attachment` to force downloads
- Prevents browser from opening files inline
- Preserves original filename

## Code Style

### Go

- Use `gin.H` for JSON responses
- Clean paths with `filepath.Clean()`
- Use `filepath.Join()` for cross-platform path handling
- Validate security constraints early in handlers

### TypeScript/React

- Functional components with hooks
- Material-UI components for consistent design
- Proper error boundaries and loading states
- Type-safe interfaces for API responses

## Common Tasks

### Adding a New API Endpoint

1. Add route in `setupRoutes()` function
2. Validate and sanitize inputs
3. Check security constraints (path validation)
4. Return JSON response with proper HTTP status

### Modifying the Frontend

1. Edit `frontend/src/App.tsx`
2. Test with `bun run dev` (for development)
3. Build with `bun run build`
4. Rebuild Go binary to embed new frontend

### Changing File Display

- Modify the `files` mapping in `loadDirectory()`
- Update `FileItem` interface to match
- Adjust Material-UI components in JSX

## Testing Tips

- Test with directories containing `..` in paths
- Try accessing parent directories (should fail)
- Test various file types for download
- Check breadcrumb navigation at different depths
- Verify relative paths display correctly

## Known Limitations

- No file upload functionality
- No multi-file download (zip)
- No authentication/authorization
- No HTTPS support (use reverse proxy if needed)
- File metadata limited to size and modified time
