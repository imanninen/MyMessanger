| Endpoint | Body | Response |
| --- | --- | --- |
| `POST /auth/register` | `{username, password}` | `201 {user_id}` · `409` if taken · `400` if invalid |
| `POST /auth/login` | `{username, password}` | `200 {access_token, refresh_token, expires_in}` · `401` |
| `POST /auth/refresh` | `{refresh_token}` | `200` new pair (old token revoked) · `401` |
| `POST /auth/logout` | `{refresh_token}` | `204` |
| `GET /healthz` | `200` |  |