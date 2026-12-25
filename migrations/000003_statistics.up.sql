CREATE TABLE chronos.statistics (
    id               SERIAL         PRIMARY KEY,
    user_id          INTEGER        NOT NULL REFERENCES chronos.users(id) ON DELETE CASCADE,
    type             VARCHAR(20)    NOT NULL CHECK (type IN ('задача', 'встреча')),
    total_tasks      INTEGER        NOT NULL DEFAULT 0 CHECK (total_tasks >= 0),
    completed_tasks  INTEGER        NOT NULL DEFAULT 0 CHECK (completed_tasks >= 0),

    UNIQUE (user_id, type),
    CHECK (completed_tasks <= total_tasks)
);

INSERT INTO chronos.statistics (user_id, type, total_tasks, completed_tasks)
SELECT users.id, activity_types.type, count(task.id)::integer,
       count(task.id) FILTER (WHERE task.completed)::integer
FROM chronos.users AS users

CROSS JOIN (VALUES ('задача'::varchar(20)), ('встреча'::varchar(20))) AS activity_types(type)
LEFT JOIN chronos.task AS task
       ON task.user_id = users.id
      AND NOT task.is_list_marker
      AND task.type = activity_types.type
GROUP BY users.id, activity_types.type;
