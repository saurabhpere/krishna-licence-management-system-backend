#!/bin/bash

# License Management System Setup Script

echo "🚀 Setting up License Management System..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    echo "   Visit: https://golang.org/doc/install"
    exit 1
fi

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "⚠️  Docker is not installed. You can still run locally with Go."
    echo "   Visit: https://docs.docker.com/get-docker/"
fi

echo "✅ Prerequisites check complete"

# Install dependencies
echo "📦 Installing dependencies..."
go mod tidy

# Initialize admin user
echo "👤 Creating admin user..."
go run scripts/init_admin.go

echo ""
echo "🎉 Setup complete!"
echo ""
echo "📋 Next steps:"
echo "   1. Run the application:"
echo "      go run main.go"
echo "   OR"
echo "      make run"
echo ""
echo "   2. Access the API:"
echo "      http://localhost:8080"
echo ""
echo "   3. Health check:"
echo "      http://localhost:8080/health"
echo ""
echo "   4. Admin credentials:"
echo "      Email: admin@example.com"
echo "      Password: admin123"
echo ""
echo "   5. View API documentation:"
echo "      Import openapi.yaml into Swagger UI, Postman, or Insomnia"
echo ""
echo "🐳 Docker alternative:"
echo "   docker-compose up --build"
echo ""
echo "📚 For more information, see README.md"
