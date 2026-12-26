| Endpoint | Body | Response |
| --- | --- | --- |
| `POST /api/v1/auth/register` | `{username, password}` | `201 {user_id, username}` · `400 invalid_username / invalid_password` · `409 username_taken` |
| `POST /api/v1/auth/login` | `{username, password}` | `200 {access_token, refresh_token, expires_in}` · `401` |
| `POST /api/v1/auth/refresh` | `{refresh_token}` | `200` new pair (old token revoked) · `401` |
| `POST /api/v1/auth/logout` | `{refresh_token}` | `204` |
| `GET /healthz` (internal, not exposed via nginx) | `200` |  |