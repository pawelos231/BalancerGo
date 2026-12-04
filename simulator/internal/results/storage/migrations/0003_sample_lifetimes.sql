-- Backend IDs can be removed and added again with fresh counters.
-- Keep those observations in distinct counter-differencing partitions.
ALTER TABLE metric_samples ADD COLUMN endpoint_lifetime NUMERIC(20,0) NOT NULL DEFAULT 0
    CHECK (endpoint_lifetime >= 0 AND endpoint_lifetime <= 18446744073709551615);
