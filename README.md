# Chronos Backend

## Local authentication setup

Generate a private signing key with `openssl rand -base64 32`, then put its output in the ignored `.env` file:

```env
AUTH_JWT_SECRET=paste-generated-value-here
AUTH_ACCESS_TOKEN_TTL=15m
AUTH_REFRESH_TOKEN_TTL=720h
```

Do not commit the generated secret. Apply migrations before starting the API:

```sh
make docker-up
make migrate-up
make chronos-run
```

The local API uses HTTP. Authentication endpoints are:

- `POST /api/v1/register`
- `POST /api/v1/login`
- `GET /api/v1/auth/me` with `Authorization: Bearer <access_token>`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`

Registration and login return an access JWT and a refresh token. The database stores only the refresh-token hash.

## Plans

- `GET /api/v1/plans` returns all plans in ID order.
- `GET /api/v1/plans/{id}` returns a plan and its features.
- `POST /api/v1/plans`, `PATCH /api/v1/plans/{id}`, and `DELETE /api/v1/plans/{id}` require an administrator access token.

Plan create and patch requests accept plan fields (`name`, `price`, `description`, `duration_days`, `popular`, `active`, `trial`) and an optional `features` array of strings. Feature positions are assigned by array order, and plan responses return features as an array of strings. Patching `features` replaces the complete list.
