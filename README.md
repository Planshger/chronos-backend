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

## Tasks

Task endpoints require an access token and allow users to manage only their own tasks (administrators may manage any user's tasks).

- `GET /api/v1/tasks?userId={userId}` returns an array containing the user's task list, or an empty array when the user has not created tasks yet.
- `POST /api/v1/tasks` creates a task list using `{ "userId": 4, "tasks": { "2026-11-14": [{ "id": "<uuid>", "title": "Task", "description": "", "type": "задача" }] } }`.
- `PATCH /api/v1/tasks/{id}` replaces the full grouped task list. Existing tasks retain their `completed`, `created_at`, and `completed_at` values; new tasks start incomplete.

Task responses include `completed`, `created_at`, and `completed_at` on every item. The request accepts ISO calendar dates (`YYYY-MM-DD`), UUID task IDs, and task types `задача` or `встреча`.
