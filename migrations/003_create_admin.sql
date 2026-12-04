INSERT INTO users (username, email, password_hash, role)
VALUES ('admin', 'admin@library.kz', '$2a$10$heqfgotLuzslNQgXxrlHg.5sAakzTmU/4dHk.I/CKF6bpvEcxXsX.', 'ADMIN')
ON CONFLICT (email) DO UPDATE SET role = 'ADMIN';
