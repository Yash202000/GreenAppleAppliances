#!/bin/bash
# Run this ONCE on your server before starting docker compose.
# Usage: ./init-ssl.sh [domain] [email]
# Defaults to greenappleappliances.com / sumeet@greenappleappliances.com

set -e

DOMAIN=${1:-greenappleappliances.com}
EMAIL=${2:-sumeet@greenappleappliances.com}

# Support both Docker Compose v1 (docker-compose) and v2 (docker compose)
if command -v docker-compose &>/dev/null; then
  DC="docker-compose"
else
  DC="docker compose"
fi

echo "Domain : $DOMAIN"
echo "Email  : $EMAIL"

CERT_PATH="./certbot-conf/live/$DOMAIN"

# Download recommended TLS params from certbot if not present
if [ ! -f "./certbot-conf/options-ssl-nginx.conf" ]; then
  echo "Downloading recommended SSL options..."
  mkdir -p ./certbot-conf
  curl -s https://raw.githubusercontent.com/certbot/certbot/master/certbot-nginx/certbot_nginx/_internal/tls_configs/options-ssl-nginx.conf \
    -o ./certbot-conf/options-ssl-nginx.conf
  openssl dhparam -out ./certbot-conf/ssl-dhparams.pem 2048
fi

# Remove any previous failed/dummy cert so certbot can run cleanly
rm -rf "./certbot-conf/live/$DOMAIN" "./certbot-conf/renewal/$DOMAIN.conf"

# Create dummy certs so nginx can start after cert is obtained
mkdir -p "$CERT_PATH"
if [ ! -f "$CERT_PATH/fullchain.pem" ]; then
  echo "Creating temporary self-signed certificate..."
  openssl req -x509 -nodes -newkey rsa:2048 -days 1 \
    -keyout "$CERT_PATH/privkey.pem" \
    -out    "$CERT_PATH/fullchain.pem" \
    -subj   "/CN=localhost" 2>/dev/null
fi

# Use standalone mode — certbot binds port 80 directly (no nginx needed)
echo "Requesting certificate from Let's Encrypt (standalone)..."
docker run --rm \
  -p 80:80 \
  -v "$(pwd)/certbot-conf:/etc/letsencrypt" \
  certbot/certbot certonly \
  --standalone \
  --email "$EMAIL" \
  --agree-tos \
  --no-eff-email \
  -d "$DOMAIN"

echo "Certificate obtained! Starting services..."
$DC up -d

echo "Reloading nginx with real certificate..."
$DC exec web nginx -s reload

echo ""
echo "SSL setup complete! Site is live at https://$DOMAIN"
echo "Certificate will auto-renew via the certbot container."
