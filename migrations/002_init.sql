
-- 1. Дополнительные аптеки (до 40 штук всего)
INSERT INTO pharmacies (name, address, phone, working_hours, is_active)
SELECT
    'Аптека №' || g                                                   AS name,
    (ARRAY[
        'ул. Ленина','ул. Тверская','Невский проспект','ул. Пушкина','проспект Мира',
        'ул. Садовая','ул. Советская','проспект Космонавтов','ул. Чапаева','ул. Дзержинского',
        'ул. Кирова','ул. Красная','ул. Зеленая','ул. Парковая','ул. Школьная',
        'ул. Полевая','ул. Центральная','ул. Новая','ул. Лесная'
        ])[ ((g-3) % 19) + 1 ]                                           -- цикл по 19 улицам
        || ', д. ' || (10 + (random()*90)::int)                       AS address,
    '+7' || LPAD((900000000 + g)::text, 10, '0')                      AS phone,
    (ARRAY['8:00-20:00','9:00-21:00','8:00-22:00','круглосуточно'])[
        ((g-3) % 4) + 1                                               -- чередуем режимы
        ]                                                                AS working_hours,
    true                                                              AS is_active
FROM generate_series(3, 40) AS g;

-- 2. Клиенты (400 шт, role_id = 1)

\set seed_pwd '$2a$10$DbkViMD8aaxhKVPeMk.G.OPa1/7yACzKAv62yo/4hK3Lfzprgxeja'

INSERT INTO users (email, password_hash, full_name, phone, role_id)
SELECT
    'user' || g || '@test.com'                                    AS email,
    :'seed_pwd'                                                   AS password_hash,
    'Пользователь ' || g                                          AS full_name,
    '+79' || LPAD((100000000 + g)::text, 9, '0')                  AS phone,
    1                                                             AS role_id
FROM generate_series(1, 400) AS g;

-- 3. Операторы аптек (по одному на аптеку, role_id = 2)

\set pharm_pwd '$2a$10$DbkViMD8aaxhKVPeMk.G.OPa1/7yACzKAv62yo/4hK3Lfzprgxeja'

INSERT INTO users (email, password_hash, full_name, phone, role_id, pharmacy_id)
SELECT
    'operator' || ph.id || '@test.com'                AS email,
    :'pharm_pwd'                                      AS password_hash,
    'Оператор аптеки ' || ph.id                       AS full_name,
    '+78' || LPAD((100000000 + ph.id)::text, 9, '0')  AS phone,
    2                                                 AS role_id,
    ph.id                                             AS pharmacy_id
FROM pharmacies ph
WHERE ph.id NOT IN (SELECT pharmacy_id FROM users WHERE role_id = 2);

-- 4. Товары (300 шт) с нормальной рандомизацией

INSERT INTO products (name, inn, manufacturer, category_id, form, dosage, prescription_required)
SELECT
    base_name || ' ' || g                                           AS name,
    base_name                                                       AS inn,
    (ARRAY[
        'Фармстандарт','Гедеон Рихтер','Сандоз','Тева','Байер',
        'КРКА','Берлин-Хеми','Нижфарм','Акрихин','STADA'
        ])[ ((g-1) % 10) + 1 ]                                         AS manufacturer,
    ((g - 1) % 3) + 1                                               AS category_id,
    (ARRAY['таблетки','капсулы','суспензия','раствор','сироп'])[
        ((g-1) % 5) + 1
        ]                                                              AS form,
    (ARRAY['50 мг','100 мг','200 мг','250 мг','500 мг'])[
        ((g*7) % 5) + 1                                             -- другой шаг, чтобы не совпадало с form
        ]                                                              AS dosage,
    (g % 4 = 0)                                                     AS prescription_required
FROM generate_series(1, 300) AS g
         CROSS JOIN LATERAL (
    SELECT (ARRAY[
        'Нурофен','Парацетамол','Цитрамон','Ибупрофен','Мезим',
        'Фестал','Супрастин','Лоратадин','Амоксициллин','Азитромицин',
        'Цефтриаксон','Флуконазол','Диклофенак','Кеторол','Но-шпа',
        'Эссенциале','Омепразол','Пенталгин','Корвалол','Аскорбинка',
        'Лизобакт','Тантум Верде','Стрепсилс','Граммидин','Флемоксин',
        'Амбробене','Лазолван','Синекод','Називин','Отривин'
        ])[ ((g-1) % 30) + 1 ] AS base_name
    ) dn;


-- 5. Остатки (stock): до 120 товаров на аптеку

INSERT INTO stock (pharmacy_id, product_id, price, quantity)
SELECT
    ph.id                                              AS pharmacy_id,
    p.id                                               AS product_id,
    (100 + (random() * 700))::numeric(10,2)            AS price,
    (5 + (random() * 40))::int                         AS quantity
FROM pharmacies ph
         CROSS JOIN LATERAL (
    SELECT id
    FROM products
    WHERE random() < 0.4
    LIMIT 120
    ) p;

-- 6. Заказы (orders) — по 40 на аптеку

INSERT INTO orders (user_id, pharmacy_id, status, total_amount, created_at, updated_at)
SELECT
    u.id AS user_id,
    ph.id AS pharmacy_id,
    (ARRAY['created','confirmed','completed','cancelled'])[
        (random()*3)::int + 1
        ]                                                  AS status,
    0::numeric(12,2)                                   AS total_amount,
    now() - (g || ' minutes')::interval               AS created_at,
    now() - (g || ' minutes')::interval               AS updated_at
FROM pharmacies ph
         CROSS JOIN generate_series(1, 40) AS g
         CROSS JOIN LATERAL (
    SELECT id
    FROM users
    WHERE role_id = 1
    ORDER BY random()
    LIMIT 1
    ) u;

-- 7. Позиции заказов (order_items) 1–3 на заказ

INSERT INTO order_items (order_id, stock_id, quantity, price_at_order)
SELECT
    o.id                                           AS order_id,
    s.id                                           AS stock_id,
    (1 + (random()*2)::int)                        AS quantity,
    s.price                                        AS price_at_order
FROM orders o
         CROSS JOIN LATERAL (
    SELECT id, price
    FROM stock
    WHERE pharmacy_id = o.pharmacy_id
    ORDER BY random()
    LIMIT (1 + (random()*2)::int)
    ) s;

-- 8. Пересчёт total_amount

UPDATE orders o
SET total_amount = sub.sum_amount
FROM (
         SELECT
             order_id,
             SUM(quantity * price_at_order)::numeric(12,2) AS sum_amount
         FROM order_items
         GROUP BY order_id
     ) sub
WHERE o.id = sub.order_id;

-- 9. Рецепты (prescriptions) для части клиентов и рецептурных товаров

INSERT INTO prescriptions (user_id, product_id, doctor_name, issue_date, expiry_date, is_used)
SELECT
    u.id,
    p.id,
    'Врач №' || ((random()*50)::int + 1)                        AS doctor_name,
    (now()::date - ((random()*60)::int))                        AS issue_date,
    (now()::date + ((random()*30)::int))                        AS expiry_date,
    (random() < 0.3)                                            AS is_used
FROM users u
         CROSS JOIN LATERAL (
    SELECT id
    FROM products
    WHERE prescription_required = true
    ORDER BY random()
    LIMIT 1
    ) p
WHERE u.role_id = 1
  AND random() < 0.3;

-- 10. Отзывы на аптеки (pharmacy_reviews), распределённые по всем аптекам

INSERT INTO pharmacy_reviews (user_id, pharmacy_id, rating, comment)
WITH customer_rows AS (
    SELECT
        u.id,
        row_number() OVER (ORDER BY u.id) AS rn
    FROM users u
    WHERE u.role_id = 1
      AND random() < 0.5     
),
     ph_cnt AS (
         SELECT count(*) AS total FROM pharmacies
     )
SELECT
    c.id                                                        AS user_id,
    ((c.rn - 1) % ph_cnt.total) + 1                             AS pharmacy_id,
    (1 + (random()*4)::int)                                    AS rating,
    NULL                                                       AS comment
FROM customer_rows c
         CROSS JOIN ph_cnt
ON CONFLICT (user_id, pharmacy_id) DO NOTHING;
