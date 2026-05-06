CREATE TABLE public_holidays_2026 (
    id SERIAL PRIMARY KEY,
    holiday_date DATE NOT NULL,
    day_of_week VARCHAR(15),
    occasion VARCHAR(100) NOT NULL
);
