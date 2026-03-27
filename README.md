Стек - Golang, PostgreSQL

Чтобы развернуть проект нужно создать .env пример ключей можно взять из .env-example

Дальше запустить PostgreSQL командой docker-compose up -d

Дальше поднять миграции командой make migrate-pg-up

Теперь можно запустить проект командой make run

Теперь в Postman надо импортировать коллекцию из файла Promocode.postman_collection.json который в корне проекта лежит

Всё, теперь в Postman можно вызывать эндпоинты

Весь основной код в internal/features/promocode
