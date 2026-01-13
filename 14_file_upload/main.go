package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ============================================
// CONFIG
// ============================================

const (
	uploadDir     = "./uploads"
	maxFileSize   = 10 << 20 // 10 MB
	maxFiles      = 5        // Max files per request
)

var allowedTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"application/pdf": true,
	"text/plain":      true,
}

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".pdf":  true,
	".txt":  true,
}

// ============================================
// MODELS
// ============================================

type FileInfo struct {
	ID           string `json:"id"`
	OriginalName string `json:"original_name"`
	StoredName   string `json:"stored_name"`
	Size         int64  `json:"size"`
	MimeType     string `json:"mime_type"`
	URL          string `json:"url"`
	Checksum     string `json:"checksum"`
	UploadedAt   string `json:"uploaded_at"`
}

// ============================================
// MAIN
// ============================================

func main() {
	// Create upload directory
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal("Failed to create upload directory:", err)
	}

	r := gin.Default()

	// Set max multipart memory
	r.MaxMultipartMemory = maxFileSize

	// Serve uploaded files
	r.Static("/uploads", uploadDir)

	// Upload endpoints
	r.POST("/upload/single", uploadSingle)
	r.POST("/upload/multiple", uploadMultiple)
	r.POST("/upload/chunked", uploadChunked)

	// File management
	r.GET("/files", listFiles)
	r.GET("/files/:id", getFile)
	r.DELETE("/files/:id", deleteFile)

	// Serve HTML test page
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, htmlPage)
	})

	log.Println("🚀 File upload server running on http://localhost:8080")
	r.Run(":8080")
}

// ============================================
// HANDLERS
// ============================================

// Single file upload
func uploadSingle(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Validate file
	if err := validateFile(file); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Save file
	fileInfo, err := saveFile(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "File uploaded successfully",
		"file":    fileInfo,
	})
}

// Multiple files upload
func uploadMultiple(c *gin.Context) {
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No files uploaded"})
		return
	}

	if len(files) > maxFiles {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Too many files. Max: %d", maxFiles),
		})
		return
	}

	var uploaded []FileInfo
	var errors []string

	for _, file := range files {
		// Validate
		if err := validateFile(file); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %s", file.Filename, err.Error()))
			continue
		}

		// Save
		fileInfo, err := saveFile(file)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: failed to save", file.Filename))
			continue
		}

		uploaded = append(uploaded, *fileInfo)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  len(errors) == 0,
		"uploaded": uploaded,
		"errors":   errors,
		"total":    len(files),
		"saved":    len(uploaded),
	})
}

// Chunked upload (for large files)
func uploadChunked(c *gin.Context) {
	// Get chunk info
	chunkNumber := c.PostForm("chunk_number")
	totalChunks := c.PostForm("total_chunks")
	fileID := c.PostForm("file_id")
	fileName := c.PostForm("file_name")

	if fileID == "" {
		fileID = uuid.New().String()
	}

	// Get chunk data
	chunk, err := c.FormFile("chunk")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No chunk data"})
		return
	}

	// Create temp directory for chunks
	chunkDir := filepath.Join(uploadDir, "chunks", fileID)
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create chunk directory"})
		return
	}

	// Save chunk
	chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%s", chunkNumber))
	if err := c.SaveUploadedFile(chunk, chunkPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save chunk"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"file_id":      fileID,
		"chunk_number": chunkNumber,
		"total_chunks": totalChunks,
		"file_name":    fileName,
		"message":      "Chunk uploaded",
	})
}

func listFiles(c *gin.Context) {
	var files []FileInfo

	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list files"})
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, _ := entry.Info()
		files = append(files, FileInfo{
			StoredName: entry.Name(),
			Size:       info.Size(),
			URL:        "/uploads/" + entry.Name(),
			UploadedAt: info.ModTime().Format(time.RFC3339),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"files":   files,
		"total":   len(files),
	})
}

func getFile(c *gin.Context) {
	id := c.Param("id")
	filePath := filepath.Join(uploadDir, id)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	c.File(filePath)
}

func deleteFile(c *gin.Context) {
	id := c.Param("id")

	// Prevent directory traversal
	if strings.Contains(id, "..") || strings.Contains(id, "/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	filePath := filepath.Join(uploadDir, id)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	if err := os.Remove(filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "File deleted",
	})
}

// ============================================
// HELPERS
// ============================================

func validateFile(file *multipart.FileHeader) error {
	// Check size
	if file.Size > maxFileSize {
		return fmt.Errorf("file too large (max: %d MB)", maxFileSize>>20)
	}

	// Check extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		return fmt.Errorf("file type not allowed: %s", ext)
	}

	// Check MIME type
	f, err := file.Open()
	if err != nil {
		return fmt.Errorf("cannot read file")
	}
	defer f.Close()

	// Read first 512 bytes to detect content type
	buffer := make([]byte, 512)
	_, err = f.Read(buffer)
	if err != nil && err != io.EOF {
		return fmt.Errorf("cannot read file content")
	}

	contentType := http.DetectContentType(buffer)
	if !allowedTypes[contentType] {
		return fmt.Errorf("content type not allowed: %s", contentType)
	}

	return nil
}

func saveFile(file *multipart.FileHeader) (*FileInfo, error) {
	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	storedName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	filePath := filepath.Join(uploadDir, storedName)

	// Open source file
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// Create destination file
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	// Calculate checksum while copying
	hash := md5.New()
	writer := io.MultiWriter(dst, hash)

	if _, err := io.Copy(writer, src); err != nil {
		os.Remove(filePath) // Cleanup on error
		return nil, err
	}

	checksum := fmt.Sprintf("%x", hash.Sum(nil))

	// Detect content type
	f, _ := os.Open(filePath)
	buffer := make([]byte, 512)
	f.Read(buffer)
	f.Close()
	contentType := http.DetectContentType(buffer)

	return &FileInfo{
		ID:           storedName,
		OriginalName: file.Filename,
		StoredName:   storedName,
		Size:         file.Size,
		MimeType:     contentType,
		URL:          "/uploads/" + storedName,
		Checksum:     checksum,
		UploadedAt:   time.Now().Format(time.RFC3339),
	}, nil
}

import "mime/multipart"

// ============================================
// HTML TEST PAGE
// ============================================

const htmlPage = `
<!DOCTYPE html>
<html>
<head>
    <title>Go File Upload</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        .upload-box { border: 2px dashed #ccc; padding: 40px; text-align: center; margin: 20px 0; }
        .upload-box:hover { border-color: #4CAF50; }
        input[type="file"] { margin: 10px 0; }
        button { padding: 10px 20px; background: #4CAF50; color: white; border: none; cursor: pointer; margin: 5px; }
        button:hover { background: #45a049; }
        .result { background: #f5f5f5; padding: 15px; margin-top: 20px; border-radius: 4px; }
        pre { background: #263238; color: #aed581; padding: 15px; border-radius: 4px; overflow-x: auto; }
        .file-list { margin-top: 20px; }
        .file-item { display: flex; justify-content: space-between; padding: 10px; border-bottom: 1px solid #eee; }
        .delete-btn { background: #f44336; }
    </style>
</head>
<body>
    <h1>📁 Go File Upload Demo</h1>

    <h2>Single File Upload</h2>
    <div class="upload-box">
        <input type="file" id="singleFile">
        <br>
        <button onclick="uploadSingle()">Upload Single</button>
    </div>

    <h2>Multiple Files Upload</h2>
    <div class="upload-box">
        <input type="file" id="multipleFiles" multiple>
        <br>
        <button onclick="uploadMultiple()">Upload Multiple</button>
    </div>

    <div class="result" id="result"></div>

    <h2>Uploaded Files</h2>
    <button onclick="loadFiles()">Refresh List</button>
    <div class="file-list" id="fileList"></div>

    <script>
        async function uploadSingle() {
            const file = document.getElementById('singleFile').files[0];
            if (!file) return alert('Please select a file');

            const formData = new FormData();
            formData.append('file', file);

            try {
                const res = await fetch('/upload/single', { method: 'POST', body: formData });
                const data = await res.json();
                document.getElementById('result').innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
                loadFiles();
            } catch (err) {
                alert('Upload failed: ' + err.message);
            }
        }

        async function uploadMultiple() {
            const files = document.getElementById('multipleFiles').files;
            if (!files.length) return alert('Please select files');

            const formData = new FormData();
            for (let file of files) {
                formData.append('files', file);
            }

            try {
                const res = await fetch('/upload/multiple', { method: 'POST', body: formData });
                const data = await res.json();
                document.getElementById('result').innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
                loadFiles();
            } catch (err) {
                alert('Upload failed: ' + err.message);
            }
        }

        async function loadFiles() {
            try {
                const res = await fetch('/files');
                const data = await res.json();
                const html = data.files.map(f =>
                    '<div class="file-item">' +
                    '<a href="' + f.url + '" target="_blank">' + f.stored_name + '</a>' +
                    '<span>' + (f.size / 1024).toFixed(1) + ' KB</span>' +
                    '<button class="delete-btn" onclick="deleteFile(\'' + f.stored_name + '\')">Delete</button>' +
                    '</div>'
                ).join('');
                document.getElementById('fileList').innerHTML = html || '<p>No files</p>';
            } catch (err) {
                console.error(err);
            }
        }

        async function deleteFile(id) {
            if (!confirm('Delete this file?')) return;
            try {
                await fetch('/files/' + id, { method: 'DELETE' });
                loadFiles();
            } catch (err) {
                alert('Delete failed');
            }
        }

        loadFiles();
    </script>
</body>
</html>
`
