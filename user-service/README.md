User Service (Node.js + Express)

Features:
- Signup (POST /api/auth/signup)
- Login (POST /api/auth/login)
- Get profile (GET /api/auth/me) — requires Bearer token
- Health check (GET /health)

Run locally (needs a MySQL instance):

1. Create a `.env` file with DB credentials, for example:

DB_HOST=localhost
DB_USER=appuser
DB_PASS=apppassword
DB_NAME=bookstore
JWT_SECRET=change-me

2. Install deps and run:

npm ci
npm start

Tests:

npm test

Docker:

docker build -t user-service:local .

