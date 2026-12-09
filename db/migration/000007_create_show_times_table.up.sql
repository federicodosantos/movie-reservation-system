CREATE TABLE IF NOT EXISTS showTimes(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    show_time timestamptz NOT NULL,
    end_time timestamptz NOT NULL CHECK (end_time > show_time),
    movie_id BIGINT NOT NULL,
    teater_id INT NOT NULL,
    canceled_at timestamptz,
    cancel_reason varchar(255),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    -- composite unique
    CONSTRAINT uq_show_times_id_teater UNIQUE (id, teater_id),

    -- unique constraint
    CHECK ((canceled_at IS NULL AND cancel_reason IS NULL) OR (canceled_at IS NOT NULL AND cancel_reason IS NOT NULL)),

    -- FK constraint
    CONSTRAINT fk_showTimes_movies
        FOREIGN KEY (movie_id)
        REFERENCES movies(id),

    CONSTRAINT fk_showTimes_teaters
        FOREIGN KEY (teater_id)
        REFERENCES teaters(id),

    -- exclusion constraint for overlap time
    CONSTRAINT excl_show_overlap EXCLUDE USING GIST (
    teater_id WITH =,
    tstzrange(show_time, end_time) WITH &&
    ) WHERE (canceled_at IS NULL)
);
