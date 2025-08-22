# Arcadia Grants API Documentation

## Overview

The Arcadia Grants API provides a comprehensive interface for managing grants, voting, charity projects, and blockchain interactions. The API follows RESTful principles and uses JSON for data exchange.

## Base URL

- **Production**: `https://api.arcadia-grants.com`
- **Staging**: `https://api-staging.arcadia-grants.com`
- **Development**: `http://localhost:8080`

## Authentication

The API supports multiple authentication methods:

### JWT Token Authentication
```http
Authorization: Bearer <jwt_token>
```

### API Key Authentication
```http
X-API-Key: <api_key>
```

### Wallet Authentication
```http
X-Wallet-Signature: <signature>
X-Wallet-Message: <message>
```

## Response Format

All API responses follow this standard format:

```json
{
  "success": true,
  "data": {},
  "message": "Operation successful",
  "error": null
}
```

## Error Handling

Errors are returned with appropriate HTTP status codes:

- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `422` - Validation Error
- `500` - Internal Server Error

## Endpoints

### Authentication

#### POST /auth/register
Register a new user account.

**Request Body:**
```json
{
  "username": "string",
  "email": "string",
  "password": "string",
  "wallet_address": "string (optional)"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "username": "string",
      "email": "string",
      "wallet_address": "string",
      "created_at": "2024-01-28T10:00:00Z"
    },
    "token": "jwt_token"
  }
}
```

#### POST /auth/login
Authenticate user with email and password.

**Request Body:**
```json
{
  "email": "string",
  "password": "string"
}
```

#### POST /auth/wallet-login
Authenticate user with wallet signature.

**Request Body:**
```json
{
  "wallet_address": "string",
  "signature": "string",
  "message": "string"
}
```

#### GET /auth/profile
Get current user profile.

**Headers:**
```http
Authorization: Bearer <jwt_token>
```

#### PUT /auth/profile
Update user profile.

**Request Body:**
```json
{
  "username": "string (optional)",
  "email": "string (optional)",
  "bio": "string (optional)"
}
```

### Grants

#### GET /grants
Get list of grants with pagination and filtering.

**Query Parameters:**
- `page` (int) - Page number (default: 1)
- `limit` (int) - Items per page (default: 10, max: 100)
- `status` (string) - Filter by status (pending, approved, funded, rejected)
- `type` (string) - Filter by grant type (development, education, research, charity)
- `search` (string) - Search in title and description

**Response:**
```json
{
  "success": true,
  "data": {
    "data": [
      {
        "id": 1,
        "title": "string",
        "description": "string",
        "applicant": "string",
        "requested_amount": "string",
        "approved_amount": "string",
        "grant_type": "string",
        "status": "string",
        "created_at": "2024-01-28T10:00:00Z",
        "is_active": true
      }
    ],
    "total": 100,
    "page": 1,
    "limit": 10,
    "total_pages": 10
  }
}
```

#### GET /grants/{id}
Get specific grant details.

#### POST /grants
Create a new grant application.

**Request Body:**
```json
{
  "title": "string",
  "description": "string",
  "requested_amount": "string",
  "grant_type": "string",
  "metadata": {}
}
```

#### PUT /grants/{id}
Update grant application.

#### DELETE /grants/{id}
Delete grant application.

### Voting

#### GET /voting/sessions
Get voting sessions.

**Query Parameters:**
- `page` (int) - Page number
- `limit` (int) - Items per page
- `status` (string) - Filter by status (active, completed, upcoming)
- `search` (string) - Search in title

#### GET /voting/sessions/{id}
Get specific voting session.

#### POST /voting/vote
Submit a vote.

**Request Body:**
```json
{
  "session_id": 1,
  "approved": true,
  "weight": "string",
  "reason": "string (optional)"
}
```

#### GET /voting/sessions/{id}/results
Get voting results for a session.

### Charity

#### GET /charity/projects
Get charity projects.

**Query Parameters:**
- `page` (int) - Page number
- `limit` (int) - Items per page
- `category` (string) - Filter by category
- `status` (string) - Filter by status (active, completed, funding)
- `search` (string) - Search in title

#### GET /charity/projects/{id}
Get specific charity project.

#### POST /charity/projects
Create a new charity project.

**Request Body:**
```json
{
  "title": "string",
  "description": "string",
  "category": "string",
  "target_amount": "string",
  "organizer": "string",
  "location": "string",
  "end_date": "2024-12-31T23:59:59Z"
}
```

#### POST /charity/donations
Make a donation.

**Request Body:**
```json
{
  "project_id": 1,
  "amount": "string",
  "anonymous": false,
  "message": "string (optional)"
}
```

#### GET /charity/donations
Get donations.

**Query Parameters:**
- `project_id` (int) - Filter by project ID

### Distribution

#### GET /distribution
Get fund distributions.

**Query Parameters:**
- `page` (int) - Page number
- `limit` (int) - Items per page
- `status` (string) - Filter by status (pending, completed, failed)

#### GET /distribution/{id}
Get specific distribution.

#### POST /distribution/{id}/execute
Execute a distribution.

### Integrations

#### POST /integrations/arcadia-id/verify
Verify identity with Arcadia ID.

**Request Body:**
```json
{
  "wallet_address": "string"
}
```

#### GET /integrations/arcadia-id/{wallet_address}
Get identity information.

#### POST /integrations/arcadia-pay/payments
Create payment with Arcadia Pay.

**Request Body:**
```json
{
  "amount": "string",
  "recipient": "string",
  "description": "string"
}
```

#### GET /integrations/arcadia-pay/payments/{payment_id}
Get payment status.

#### GET /integrations/arcadia-pay/balance/{wallet_address}
Get wallet balance.

#### GET /integrations/security/scan/{tx_hash}
Scan transaction for security issues.

#### GET /integrations/security/validate/{address}
Validate blockchain address.

#### POST /integrations/telegram/notify
Send Telegram notification.

**Request Body:**
```json
{
  "message": "string"
}
```

#### POST /integrations/telegram/grants/{grant_id}/notify
Send grant-specific notification.

**Request Body:**
```json
{
  "notification_type": "string"
}
```

## Rate Limiting

API requests are rate limited to:
- 100 requests per minute per IP
- 1000 requests per hour per authenticated user

Rate limit headers are included in responses:
```http
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1643371200
```

## Webhooks

The API supports webhooks for real-time notifications:

### Webhook Events
- `grant.created` - New grant application
- `grant.approved` - Grant approved
- `grant.funded` - Grant funded
- `vote.submitted` - New vote submitted
- `voting.completed` - Voting session completed
- `donation.received` - New donation
- `distribution.executed` - Fund distribution executed

### Webhook Configuration
```json
{
  "url": "https://your-domain.com/webhook",
  "events": ["grant.created", "grant.approved"],
  "secret": "webhook_secret"
}
```

## SDKs and Libraries

### JavaScript/TypeScript
```bash
npm install @arcadia-grants/sdk
```

```javascript
import { ArcadiaGrantsAPI } from '@arcadia-grants/sdk';

const api = new ArcadiaGrantsAPI({
  baseURL: 'https://api.arcadia-grants.com',
  token: 'your_jwt_token'
});

const grants = await api.grants.list();
```

### Go
```bash
go get github.com/arcadia-grants/go-sdk
```

```go
package main

import (
    "github.com/arcadia-grants/go-sdk"
)

client := sdk.NewClient("https://api.arcadia-grants.com", "your_jwt_token")
grants, err := client.Grants.List(context.Background())
```

## Support

For API support and questions:
- **Email**: api-support@arcadia-grants.com
- **Telegram**: @arcadia_grants_api_support
- **Documentation**: https://docs.arcadia-grants.com
- **Status Page**: https://status.arcadia-grants.com
