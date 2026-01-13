# File Upload with Go

## Run

```bash
cd 14_file_upload
go mod tidy
go run main.go
```

Open http://localhost:8080 to test file uploads.

## Features

- Single file upload
- Multiple files upload
- File validation (size, type, extension)
- Content-type detection
- MD5 checksum
- Chunked upload (for large files)
- File listing and deletion

## API Endpoints

```bash
# Upload single file
curl -X POST http://localhost:8080/upload/single \
  -F "file=@image.jpg"

# Upload multiple files
curl -X POST http://localhost:8080/upload/multiple \
  -F "files=@file1.jpg" \
  -F "files=@file2.png"

# List files
curl http://localhost:8080/files

# Download file
curl http://localhost:8080/uploads/filename.jpg

# Delete file
curl -X DELETE http://localhost:8080/files/filename.jpg
```

## Security Considerations

| Issue | Solution |
|-------|----------|
| File size | Limit with `maxFileSize` |
| File type | Validate extension AND content-type |
| Directory traversal | Sanitize filename, use UUID |
| Overwrite | Use unique generated names |
| Execution | Store outside web root, no execute permission |

## Validation Steps

1. **Check file size** - Reject large files
2. **Check extension** - Whitelist allowed extensions
3. **Check MIME type** - Read file header to detect real type
4. **Generate safe name** - Use UUID instead of original name
5. **Store securely** - Proper permissions, separate directory

## Response Format

```json
{
  "success": true,
  "file": {
    "id": "uuid.jpg",
    "original_name": "photo.jpg",
    "stored_name": "uuid.jpg",
    "size": 102400,
    "mime_type": "image/jpeg",
    "url": "/uploads/uuid.jpg",
    "checksum": "d41d8cd98f00b204e9800998ecf8427e",
    "uploaded_at": "2024-01-15T10:30:00Z"
  }
}
```
