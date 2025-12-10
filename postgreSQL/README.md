Создаем файл с переменными окружения из файла-примера
```
cp .env.example .env
```

Для переменной POSTGRES_USER указываем название пользователя БД, например pgadmin, для переменной POSTGRES_PASSWORD - пароль.

## Создание базы данных и использование ее в проектах

Заходим в docker-контейнер

```
docker exec -it postgres bash
```

Для подключения набираем

```
psql -Uusername
```

Создаем роль пользователя

```
CREATE USER username WITH encrypted password 'password';
```

Создаем базу данных

```
CREATE DATABASE dbname WITH OWNER username;
```