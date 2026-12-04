UPDATE users
SET role = 'ADMIN'
WHERE lower(email) = lower(:'email')
RETURNING id, username, email, role;
