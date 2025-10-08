# Docker Deployment

This branch contains Docker deployment configurations for GoCast Weather Tracker.

## Quick Start with Docker

### Using Docker Compose (Recommended)

1. **Clone and setup**
   ```bash
   git clone https://github.com/Farouk-Osman/GoCast-Weather-Tracker-.git
   cd GoCast-Weather-Tracker-
   git checkout feature/docker-deployment
   ```

2. **Set environment variables**
   ```bash
   # Create .env file
   echo "OPENWEATHERMAP_API_KEY=your_api_key_here" > .env
   ```

3. **Run with Docker Compose**
   ```bash
   docker-compose up -d
   ```

4. **Access the application**
   - Open http://localhost:8080

### Using Docker directly

```bash
# Build the image
docker build -t gocast-weather .

# Run the container
docker run -d \
  --name gocast \
  -p 8080:8080 \
  -e OPENWEATHERMAP_API_KEY=your_api_key_here \
  gocast-weather
```

## Production Deployment

### With Nginx Reverse Proxy

```bash
# Run with nginx profile
docker-compose --profile production up -d
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENWEATHERMAP_API_KEY` | Your OpenWeatherMap API key | Required |
| `PORT` | Application port | 8080 |

## Docker Image Features

- ✅ Multi-stage build for smaller image size
- ✅ Non-root user for security
- ✅ Health checks included
- ✅ Alpine Linux base for minimal footprint
- ✅ HTTPS support for API calls

## Docker Commands

```bash
# Build
docker build -t gocast-weather .

# Run
docker run -p 8080:8080 -e OPENWEATHERMAP_API_KEY=key gocast-weather

# Stop
docker stop gocast

# View logs
docker logs gocast

# Remove
docker rm gocast
```