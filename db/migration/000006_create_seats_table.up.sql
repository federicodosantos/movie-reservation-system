CREATE TABLE IF NOT EXISTS seats(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name CHAR(3) NOT NULL,
    teater_id INT NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT fk_seats_teaters
        FOREIGN KEY (teater_id)
        REFERENCES teaters(id),

    CONSTRAINT uq_seats_id_teaters UNIQUE (id, teater_id)
);
