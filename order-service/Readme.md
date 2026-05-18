# Инструкция по работе с Order Service

Данный документ содержит подробное руководство по запуску, настройке базы данных и тестированию всех эндпоинтов сервиса заказов.

## 1. Запуск сервиса

Для корректной работы системы необходимо запустить базу данных и сам микросервис.

### Запуск базы данных (Docker)
Перейдите в корневую директорию проекта (final_ap) и выполните:
docker-compose up -d

### Запуск микросервиса заказов
Перейдите в директорию сервиса и запустите его:
cd order-service
go run cmd/main.go

Сервис будет запущен на порту 50052 для gRPC соединений.

## 2. Работа с базой данных

### Список необходимых таблиц
Для работы сервиса в базе данных delivery должны быть созданы две таблицы:

1. orders:
    - id (VARCHAR 255, PRIMARY KEY): Уникальный идентификатор заказа.
    - user_id (VARCHAR 255): Идентификатор пользователя.
    - restaurant_id (VARCHAR 255): Идентификатор ресторана.
    - status (VARCHAR 50): Текущий статус заказа.
    - courier_id (VARCHAR 255): Идентификатор назначенного курьера.

2. order_items:
    - order_id (VARCHAR 255): Ссылка на заказ (Foreign Key).
    - item_id (VARCHAR 255): Идентификатор блюда.
    - name (VARCHAR 255): Название блюда.
    - quantity (INT): Количество.
    - price (DECIMAL 10, 2): Цена за единицу.

### Как проверить и инициализировать таблицы
Выполните следующую команду в терминале для удаления старых и создания новых таблиц с правильными типами данных:

docker-compose exec postgres psql -U root -d delivery -c "DROP TABLE IF EXISTS order_items; DROP TABLE IF EXISTS orders; CREATE TABLE orders (id VARCHAR(255) PRIMARY KEY, user_id VARCHAR(255) NOT NULL, restaurant_id VARCHAR(255) NOT NULL, status VARCHAR(50) NOT NULL, courier_id VARCHAR(255)); CREATE TABLE order_items (order_id VARCHAR(255) REFERENCES orders(id) ON DELETE CASCADE, item_id VARCHAR(255) NOT NULL, name VARCHAR(255) NOT NULL, quantity INT NOT NULL, price DECIMAL(10, 2) NOT NULL, PRIMARY KEY (order_id, item_id));"

### Просмотр данных в таблице
Чтобы увидеть содержимое таблицы заказов через терминал:
docker-compose exec postgres psql -U root -d delivery -c "SELECT * FROM orders;"

## 3. Проверка эндпоинтов

Все эндпоинты доступны через API Gateway на порту 8080. Логика их обработки в коде разделена на уровни:
- Роуты: api-gateway/main.go
- Бизнес-логика: order-service/internal/usecase/order_uc.go
- Работа с БД: order-service/internal/repository/postgres/order_pg.go

### Основные эндпоинты и методы проверки

1. Создание заказа
    - Метод: POST
    - URL: http://localhost:8080/api/orders
    - Тело (JSON): {"user_id": "danial_777", "restaurant_id": "aitu_canteen"}

2. Добавление позиции в заказ
    - Метод: POST
    - URL: http://localhost:8080/api/orders/{id}/items
    - Тело (JSON): {"item_id": "burger_01", "name": "CheeseBurger", "quantity": 2, "price": 1200.5}

3. Получение информации о заказе
    - Метод: GET
    - URL: http://localhost:8080/api/orders/{id}
    - Проверяется: наличие позиций, корректный статус и расчет общей суммы (total).

4. Обновление статуса заказа
    - Метод: PATCH
    - URL: http://localhost:8080/api/orders/{id}/status
    - Тело (JSON): {"status": "COOKING"}
    - Важно: В Postman выберите Body -> raw -> JSON.

5. Список заказов пользователя
    - Метод: GET
    - URL: http://localhost:8080/api/orders/user/{user_id}

6. Назначение курьера
    - Метод: POST
    - URL: http://localhost:8080/api/orders/{id}/courier
    - Тело (JSON): {"courier_id": "ivan_courier"}

7. Расчет итоговой суммы
    - Метод: GET
    - URL: http://localhost:8080/api/orders/{id}/total

8. Удаление позиции из заказа
    - Метод: DELETE
    - URL: http://localhost:8080/api/orders/{id}/items/{item_id}

9. Отмена заказа
    - Метод: POST
    - URL: http://localhost:8080/api/orders/{id}/cancel

10. Список заказов ресторана
    - Метод: GET
    - URL: http://localhost:8080/api/orders/restaurant/{restaurant_id}

11. Оплата заказа (Payment Service)
    - Метод: POST
    - URL: http://localhost:8080/api/payments
    - Тело (JSON): {"order_id": "{id}", "card_number": "1234..."}

12. Статус оплаты (Payment Service)
    - Метод: GET
    - URL: http://localhost:8080/api/payments/{order_id}/status

## 4. Расположение логики в коде

- Определение эндпоинтов (Gateway): Файл api-gateway/main.go. Содержит маппинг HTTP путей на gRPC методы.
- Обработка gRPC запросов (Server): Файл order-service/internal/delivery/grpc/order_handler.go. Принимает запросы от шлюза.
- Реализация логики (Usecase): Файл order-service/internal/usecase/order_uc.go. Здесь происходит расчет суммы и управление состояниями.
- SQL запросы (Repository): Файл order-service/internal/repository/postgres/order_pg.go. Содержит все запросы SELECT, INSERT, UPDATE к PostgreSQL.