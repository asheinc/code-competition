FROM composer:2.7 AS composer_builder

WORKDIR /app
COPY composer.json composer.lock ./
RUN composer install --no-dev --optimize-autoloader


FROM php:8.3-fpm-alpine

RUN apk add --no-cache libzip-dev \
    && docker-php-ext-install pdo_mysql opcache zip

WORKDIR /var/www/html

COPY --from=composer_builder /app/vendor /var/www/html/vendor

COPY . .

EXPOSE 9000