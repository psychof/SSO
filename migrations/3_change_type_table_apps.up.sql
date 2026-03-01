-- 1. Добавляем новую колонку
ALTER TABLE apps ADD COLUMN secret_blob BLOB;

-- 2. Копируем данные из старой колонки в новую
UPDATE apps SET secret_blob = CAST(secret AS BLOB);

-- 3. Создаем новую таблицу с нужной схемой
CREATE TABLE apps_new (
    id INTEGER PRIMARY KEY,
    name TEXT,
    secret BLOB
    -- остальные колонки
);

-- 4. Копируем данные в новую таблицу
INSERT INTO apps_new (id, name, secret)
SELECT id, name, secret_blob FROM apps;

-- 5. Удаляем старую таблицу
DROP TABLE apps;

-- 6. Переименовываем новую таблицу
ALTER TABLE apps_new RENAME TO apps;