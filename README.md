## Complaint Portal API (Go, stdlib only)

Run:

```bash
go run .
```

Default admin is created at startup; check console logs for the admin secret.

Endpoints:

- POST `/register`
  - Body: `{ "name": "Alice", "email": "alice@example.com" }`
  - Response: user with `secretCode`
- POST `/login`
  - Body: `{ "secretCode": "<code>" }`
  - Response: user details
- POST `/submitComplaint`
  - Headers: `Authorization: Bearer <user-secret>`
  - Body: `{ "title":"X", "summary":"Y", "rating":3 }`
- GET `/getAllComplaintsForUser`
  - Headers: `Authorization: Bearer <user-secret>`
- GET `/getAllComplaintsForAdmin`
  - Headers: `Authorization: Bearer <admin-secret>`
- POST `/viewComplaint`
  - Headers: `Authorization: Bearer <user-or-admin-secret>`
  - Body: `{ "complaintId":"cmp_xxx" }`
- POST `/resolveComplaint`
  - Headers: `Authorization: Bearer <admin-secret>`
  - Body: `{ "complaintId":"cmp_xxx" }`

Notes:
- Concurrency-safe via RWMutex.
- In-memory store only (no persistence).
- No third-party packages used.


\n# BugsMirror-Assignment
