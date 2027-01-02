| Endpoint | Body | Response |
| --- | --- | --- |
| `POST /api/v1/auth/register` | `{username, password}` | `201 {user_id, username}` · `400 invalid_username / invalid_password` · `409 username_taken` |
| `POST /api/v1/auth/login` | `{username, password}` | `200 {access_token, token_type, expires_in, user_id}` + `Set-Cookie: refresh_token` · `401 invalid_credentials` |
| `POST /api/v1/auth/refresh` | — (refresh cookie) | `200` same body as login + rotated cookie · `401 invalid_token` + cookie cleared |
| `POST /api/v1/auth/logout` | — (refresh cookie) | `204` + cookie cleared (idempotent, revokes the whole session) |
| `GET /healthz` (internal, not exposed via nginx) | `200` |  |

Refresh token cookie: `refresh_token`, `HttpOnly; Secure; SameSite=Strict; Path=/api/v1/auth`. Never in a JSON body.
Access token: Ed25519 JWT, claims `iss, sub (user id), aud, sid (session id), iat, exp`. Send as `Authorization: Bearer <token>`.
