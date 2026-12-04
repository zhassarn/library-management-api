INSERT INTO books (title, author, year, genre, total_copies, available_copies)
SELECT v.title, v.author, v.year, v.genre, v.total_copies, v.total_copies
FROM (VALUES
    ('Clean Code', 'Robert Martin', 2008, 'IT', 3),
    ('Clean Architecture', 'Robert Martin', 2017, 'IT', 2),
    ('The Go Programming Language', 'Alan Donovan', 2015, 'IT', 4),
    ('Абай жолы', 'Мұхтар Әуезов', 1942, 'Роман', 5),
    ('Мастер и Маргарита', 'Михаил Булгаков', 1967, 'Роман', 1)
) AS v (title, author, year, genre, total_copies)
WHERE NOT EXISTS (SELECT 1 FROM books);

INSERT INTO readers (first_name, last_name, email, age, is_active)
SELECT v.first_name, v.last_name, v.email, v.age, v.is_active
FROM (VALUES
    ('Асхат', 'Серікұлы', 'askhat@mail.kz', 21, TRUE),
    ('Айгерім', 'Нұрланқызы', 'aigerim@mail.kz', 20, TRUE),
    ('Ерлан', 'Қайратұлы', 'erlan@mail.kz', 35, FALSE)
) AS v (first_name, last_name, email, age, is_active)
WHERE NOT EXISTS (SELECT 1 FROM readers);

INSERT INTO loans (book_id, reader_id, borrowed_at, due_date, returned_at, is_returned)
SELECT b.id, r.id, v.borrowed_at, v.borrowed_at + INTERVAL '14 days', v.returned_at, v.returned_at IS NOT NULL
FROM (VALUES
    ('Clean Code', 'askhat@mail.kz', date_trunc('second', now()) - INTERVAL '70 days', date_trunc('second', now()) - INTERVAL '60 days'),
    ('Clean Code', 'aigerim@mail.kz', date_trunc('second', now()) - INTERVAL '40 days', date_trunc('second', now()) - INTERVAL '30 days'),
    ('The Go Programming Language', 'aigerim@mail.kz', date_trunc('second', now()) - INTERVAL '20 days', NULL),
    ('Абай жолы', 'askhat@mail.kz', date_trunc('second', now()) - INTERVAL '5 days', NULL)
) AS v (title, email, borrowed_at, returned_at)
JOIN books b ON b.title = v.title
JOIN readers r ON r.email = v.email
WHERE NOT EXISTS (SELECT 1 FROM loans);

UPDATE books b
SET available_copies = b.total_copies - (
    SELECT count(*) FROM loans l WHERE l.book_id = b.id AND l.is_returned = FALSE
);
