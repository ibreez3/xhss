# xhss

xhss is a HTTP server that provides an API layer for interacting with Xiaohongshu (Little Red Book) using the xhs-go SDK. It exposes RESTful endpoints for common operations such as publishing content, searching feeds, managing user profiles, and interacting with posts.

## Features

- **RESTful API**: HTTP-based API for Xiaohongshu operations
- **Login Management**: QR code login, login status checking
- **Content Publishing**: Image and video publishing with scheduling support
- **Feed Operations**: Listing, searching, and retrieving feed details
- **User Management**: Profile retrieval and management
- **Interactions**: Commenting, liking, and favoriting posts
- **Browser Automation**: Built on top of go-rod for reliable browser automation

## Installation

```bash
go get github.com/ibreez3/xhss
```

## Usage

### Running the Server

```bash
# Build and run the server
go run main.go -port=:8080

# Or with specific options
go run main.go -headless=false -bin="/path/to/chrome" -port=:8080
```

### Environment Variables

- `ROD_BROWSER_BIN`: Path to the browser binary (optional)

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Login
- `GET /api/v1/login/status` - Check login status
- `GET /api/v1/login/qrcode` - Get QR code for login
- `DELETE /api/v1/login/cookies` - Clear login cookies

### Publishing
- `POST /api/v1/publish` - Publish image content
- `POST /api/v1/publish_video` - Publish video content

### Feeds
- `GET /api/v1/feeds/list` - Get list of feeds
- `GET /api/v1/feeds/search` - Search feeds (GET)
- `POST /api/v1/feeds/search` - Search feeds (POST)
- `POST /api/v1/feeds/detail` - Get feed detail

### Users
- `POST /api/v1/user/profile` - Get user profile
- `GET /api/v1/user/me` - Get current user profile

### Interactions
- `POST /api/v1/feeds/comment` - Post a comment
- `POST /api/v1/feeds/comment/reply` - Reply to a comment

## API Usage Examples

### Publish Content

```bash
curl -X POST http://localhost:8080/api/v1/publish \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Post Title",
    "content": "This is my post content",
    "images": ["/path/to/image1.jpg", "/path/to/image2.jpg"],
    "tags": ["tag1", "tag2"]
  }'
```

### Search Feeds

```bash
curl "http://localhost:8080/api/v1/feeds/search?keyword=technology"
```

### Get User Profile

```bash
curl -X POST http://localhost:8080/api/v1/user/profile \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "xsec_token": "xsec123"
  }'
```

## Configuration

The server can be configured using command-line flags:

- `-headless=true/false`: Run in headless mode (default: true)
- `-bin`: Path to browser binary
- `-port`: Port to listen on (default: :8080)

## Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for more details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.