# Set Game Server

Сервер для игры "Сет" на Go с полной реализацией всех функций.

## Функции

- Регистрация пользователей
- Получение списка карт
- Взятие сета
- Подсчёт очков каждого игрока
- Создание и управление игровыми комнатами
- WebSocket поддержка

## Deployment

### Способ 1: Docker
```bash
docker build -t set-server .
docker run -p 8080:8080 set-server
```

### Способ 2: Прямая сборка
```bash
go build -o set-server .
./set-server
```

## API Endpoints

### Регистрация пользователя
**POST** `/user/register`

Request:
```json
{
    "nickname": "Andrey",
    "password": "strongpassword1337"
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "nickname": "Andrey",
    "accessToken": "P3Z7su6UI888hKOE"
}
```

### Создание игровой комнаты
**POST** `/set/room/create`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo"
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "gameId": 0
}
```

### Список игровых комнат
**POST** `/set/room/list`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo"
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "games": [
        {
            "id": 0
        }
    ]
}
```

### Войти в игровую комнату
**POST** `/set/room/enter`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo",
    "gameId": 0
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "gameId": 0
}
```

### Получить игровое поле
**POST** `/set/field`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo"
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "cards": [
        {
            "id": 6,
            "color": 1,
            "shape": 2,
            "fill": 3,
            "count": 1
        }
    ],
    "status": "ongoing",
    "score": 0
}
```

### Взять сет
**POST** `/set/pick`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo",
    "cards": [11, 7, 29]
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "isSet": false,
    "score": 0
}
```

### Добавить карты на поле
**POST** `/set/add`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo"
}
```

Response:
```json
{
    "success": true,
    "exception": null
}
```

### Получить очки игроков
**POST** `/set/scores`

Request:
```json
{
    "accessToken": "eY2VZi90YhhkU1Yo"
}
```

Response:
```json
{
    "success": true,
    "exception": null,
    "users": [
        {
            "name": "Sergey",
            "score": 0
        },
        {
            "name": "Andrey",
            "score": 0
        }
    ]
}
```

### WebSocket
**WS** `/set`

После подключения отправьте access token как текстовое сообщение.

## Логика игры "Сет"

Карта имеет 4 атрибута:
- **Color** (цвет): 1, 2, 3
- **Shape** (форма): 1, 2, 3
- **Fill** (заполнение): 1, 2, 3
- **Count** (количество): 1, 2, 3

Три карты образуют **Сет**, если для каждого атрибута все три карты либо имеют одинаковое значение, либо все разные значения.

### Подсчёт очков
- Правильный сет: +1 очко
- Неправильный сет: -1 очко

### Завершение игры
Игра заканчивается когда:
- Колода пуста
- На поле нет валидных сетов