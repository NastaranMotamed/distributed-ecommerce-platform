#!/bin/bash

# Distributed E-Commerce Platform - Setup Script
# This script sets up the development environment

set -e

echo "================================================"
echo "Distributed E-Commerce Platform - Setup"
echo "================================================"
echo ""

# Check prerequisites
echo "Checking prerequisites..."

# Check Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker from https://www.docker.com"
    exit 1
fi
echo "✅ Docker found: $(docker --version)"

# Check Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose"
    exit 1
fi
echo "✅ Docker Compose found: $(docker-compose --version)"

# Check Make
if ! command -v make &> /dev/null; then
    echo "❌ Make is not installed. Please install Make"
    exit 1
fi
echo "✅ Make found: $(make --version | head -n1)"

echo ""
echo "================================================"
echo "Setting up environment..."
echo "================================================"
echo ""

# Create .env if it doesn't exist
if [ ! -f .env ]; then
    echo "Creating .env file from template..."
    cp .env.example .env
    echo "✅ .env file created"
    echo ""
    echo "⚠️  IMPORTANT: Update .env with your actual Stripe API keys:"
    echo "   - STRIPE_SECRET_KEY=sk_test_..."
    echo "   - STRIPE_WEBHOOK_SECRET=whsec_..."
    echo ""
else
    echo "ℹ️  .env file already exists"
fi

echo ""
echo "================================================"
echo "Building services..."
echo "================================================"
echo ""

# Build all services
docker-compose build

echo ""
echo "✅ Build complete!"
echo ""

echo "================================================"
echo "Starting services..."
echo "================================================"
echo ""

# Start services
docker-compose up -d

echo ""
echo "⏳ Waiting for services to start..."
sleep 5

echo ""
echo "================================================"
echo "Checking service health..."
echo "================================================"
echo ""

# Check PostgreSQL
echo -n "PostgreSQL: "
if docker-compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; then
    echo "✅ Running"
else
    echo "⏳ Starting... (may take a moment)"
fi

# Check RabbitMQ
echo -n "RabbitMQ: "
if docker-compose exec -T rabbitmq rabbitmq-diagnostics ping > /dev/null 2>&1; then
    echo "✅ Running"
else
    echo "⏳ Starting... (may take a moment)"
fi

# Give services more time to start
echo "⏳ Waiting for all services to be ready..."
sleep 10

echo ""
echo "================================================"
echo "✅ Setup Complete!"
echo "================================================"
echo ""
echo "Next steps:"
echo ""
echo "1. Update your Stripe API keys in .env if not already done"
echo ""
echo "2. View service status:"
echo "   make ps"
echo ""
echo "3. View logs:"
echo "   make logs"
echo ""
echo "4. Check service health:"
echo "   make health"
echo ""
echo "5. API Endpoints:"
echo "   - Auth Service:  http://localhost:8081"
echo "   - Order Service: http://localhost:8082"
echo "   - Payment Service: http://localhost:8083"
echo "   - Notification Service: http://localhost:8084"
echo "   - RabbitMQ Dashboard: http://localhost:15672 (guest/guest)"
echo ""
echo "6. Stop services:"
echo "   make down"
echo ""
echo "For more commands, run: make help"
echo ""
