import { useState, useEffect } from "react";
import {
  Box,
  Container,
  Typography,
  List,
  ListItem,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  AppBar,
  Toolbar,
  Breadcrumbs,
  Link,
  Paper,
  CircularProgress,
} from "@mui/material";
import {
  Folder as FolderIcon,
  InsertDriveFile as FileIcon,
  Home as HomeIcon,
  Download as DownloadIcon,
} from "@mui/icons-material";
import "./index.css";

interface FileItem {
  name: string;
  isDir: boolean;
  size: number;
  modTime: string;
}

interface BrowseResponse {
  path: string;
  files: FileItem[];
}

export function App() {
  const [currentPath, setCurrentPath] = useState<string>("");
  const [files, setFiles] = useState<FileItem[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string>("");

  const loadDirectory = async (path: string = "") => {
    setLoading(true);
    setError("");
    try {
      const url = `/api/browse${path ? `?path=${encodeURIComponent(path)}` : ""}`;
      const response = await fetch(url);

      if (!response.ok) {
        throw new Error(`Failed to load directory: ${response.statusText}`);
      }

      const data: BrowseResponse = await response.json();
      setCurrentPath(data.path);
      setFiles(data.files);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load directory");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadDirectory();
  }, []);

  const handleItemClick = (item: FileItem) => {
    if (item.isDir) {
      const newPath = currentPath ? `${currentPath}/${item.name}` : item.name;
      loadDirectory(newPath);
    } else {
      const downloadPath = currentPath
        ? `${currentPath}/${item.name}`
        : item.name;
      const downloadUrl = `/api/download/${downloadPath}`;
      const a = document.createElement("a");
      a.href = downloadUrl;
      a.download = item.name;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
    }
  };

  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return "0 B";
    const k = 1024;
    const sizes = ["B", "KB", "MB", "GB", "TB"];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return `${(bytes / Math.pow(k, i)).toFixed(2)} ${sizes[i]}`;
  };

  const formatDate = (dateString: string): string => {
    const date = new Date(dateString);
    return date.toLocaleString();
  };

  const getPathSegments = () => {
    if (!currentPath) return [];
    return currentPath.split("/").filter(Boolean);
  };

  const handleBreadcrumbClick = (index: number) => {
    const segments = getPathSegments();
    const newPath = segments.slice(0, index + 1).join("/");
    loadDirectory(newPath);
  };

  return (
    <Box sx={{ display: "flex", flexDirection: "column", minHeight: "100vh" }}>
      <AppBar position="static">
        <Toolbar>
          <FolderIcon sx={{ mr: 2 }} />
          <Typography variant="h6" component="div">
            FileGopher
          </Typography>
        </Toolbar>
      </AppBar>

      <Container maxWidth="lg" sx={{ mt: 4, mb: 4, flexGrow: 1 }}>
        <Paper sx={{ p: 2, mb: 2 }}>
          <Breadcrumbs>
            <Link
              component="button"
              underline="hover"
              color="inherit"
              onClick={() => loadDirectory()}
              sx={{
                display: "flex",
                alignItems: "center",
                cursor: "pointer",
                border: "none",
                background: "none",
              }}
            >
              <HomeIcon sx={{ mr: 0.5 }} fontSize="inherit" />
              Home
            </Link>
            {getPathSegments().map((segment, index) => (
              <Link
                key={index}
                component="button"
                underline="hover"
                color="inherit"
                onClick={() => handleBreadcrumbClick(index)}
                sx={{ cursor: "pointer", border: "none", background: "none" }}
              >
                {segment}
              </Link>
            ))}
          </Breadcrumbs>
        </Paper>

        {loading ? (
          <Box sx={{ display: "flex", justifyContent: "center", p: 4 }}>
            <CircularProgress />
          </Box>
        ) : error ? (
          <Paper sx={{ p: 2 }}>
            <Typography color="error">{error}</Typography>
          </Paper>
        ) : (
          <Paper>
            <List>
              {files.length === 0 ? (
                <ListItem>
                  <ListItemText primary="No files in this directory" />
                </ListItem>
              ) : (
                files.map((file, index) => (
                  <ListItem key={index} disablePadding>
                    <ListItemButton onClick={() => handleItemClick(file)}>
                      <ListItemIcon>
                        {file.isDir ? (
                          <FolderIcon color="primary" />
                        ) : (
                          <FileIcon color="action" />
                        )}
                      </ListItemIcon>
                      <ListItemText
                        primary={file.name}
                        secondary={
                          file.isDir
                            ? "Folder"
                            : `${formatFileSize(file.size)} • ${formatDate(file.modTime)}`
                        }
                      />
                      {!file.isDir && (
                        <DownloadIcon color="action" sx={{ ml: 2 }} />
                      )}
                    </ListItemButton>
                  </ListItem>
                ))
              )}
            </List>
          </Paper>
        )}
      </Container>
    </Box>
  );
}

export default App;
