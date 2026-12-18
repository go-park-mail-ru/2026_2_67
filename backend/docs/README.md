# Документация Backend API

[← Назад к главному README](../../README.md)

## Оглавление

### Метрики
- [Мониторинг и метрики (Prometheus + Grafana)](monitoring/README.md)

### Авторизация и пользователи
- [Авторизация (`/api/v1/auth/...`)](auth/README.md)
- [Профиль покупателя (`/api/v1/buyers/{id}/profile`)](buyers/profile/README.md)
- [Корзина покупателя (`/api/v1/buyers/{id}/basket`)](buyers/basket/README.md)
- [Уведомления по заказам (планируется)](buyers/notifications/README.md)

### Каталог, поиск и отзывы
- [Товары (`/api/v1/products`)](products/README.md)
- [Поиск товаров (`/api/v1/products/search`)](products/search/README.md)
- [Отзывы на товары (`/api/v1/products/{id}/reviews`)](products/reviews/README.md)
- [Рекомендации товаров (планируется)](products/recommendations/README.md)
- [Категории (`/api/v1/categories`)](categories/README.md)
- [Поиск категорий (`/api/v1/categories/search`)](categories/search/README.md)
- [Продавцы (`/api/v1/sellers`)](sellers/README.md)
- [Поиск продавцов (`/api/v1/sellers/search`)](sellers/search/README.md)

### Заказы и доставка
- [Заказы (`/api/v1/orders`)](orders/README.md)
- [Пункты выдачи (`/api/v1/pickup_points`)](pickup_points/README.md)

### Конфигурация и мониторинг
- [OnlineConf — динамические конфиги и фича-тогглы](onlineconf/README.md)
- [Мониторинг и метрики (Prometheus + Grafana)](monitoring/README.md)
