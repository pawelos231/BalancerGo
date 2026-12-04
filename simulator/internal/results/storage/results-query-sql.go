package storage

import "fmt"

// Interpolated fragments below are chosen exclusively from fixed application
// maps and expressions. All scope, window and point-limit values are parameters.
func metricQuerySQL(column, offeredColumn, mode string) string {
	offered := "NULL::numeric"
	canonical := "SELECT * FROM source"
	available := "value IS NOT NULL"
	value, offeredValue := "value", "NULL::numeric"
	eligible := "TRUE"
	pointValue := "SUM(value_sum) / SUM(sample_count)"
	having := "TRUE"
	if mode != "value" {
		// Lifecycle and periodic observations can share a timestamp. Rates use
		// its greatest sequence once; raw observations stay stored unchanged.
		canonical = `SELECT DISTINCT ON (endpoint_id, endpoint_lifetime, virtual_time_ns) * FROM source
			ORDER BY endpoint_id, endpoint_lifetime, virtual_time_ns, sample_seq DESC`
		eligible = "previous_time IS NOT NULL AND virtual_time_ns > previous_time AND delta >= 0"
	}
	switch mode {
	case "rate":
		value = "delta * 1000000000::numeric / (virtual_time_ns - previous_time)"
		pointValue = "AVG(value_sum)"
	case "drop":
		offered = offeredColumn + "::numeric"
		available += " AND offered IS NOT NULL"
		eligible += " AND offered_delta >= 0"
		value, offeredValue = "delta", "offered_delta"
		pointValue = "100::numeric * SUM(value_sum) / NULLIF(SUM(offered_sum), 0)"
		having = "SUM(offered_sum) > 0"
	}
	return fmt.Sprintf(`
		WITH source AS (
			SELECT endpoint_id, endpoint_lifetime, virtual_time_ns, sample_seq,
				%s::numeric AS value, %s AS offered
			FROM metric_samples
			WHERE run_db_id = $1 AND endpoint_kind = $2
				AND ($3 = '' OR endpoint_id = $3)
				AND ($4 = '' OR client_group_id = $4)
				AND ($6::bigint = 0 OR virtual_time_ns < $6)
		), canonical AS (
			%s
		), available AS (
			SELECT * FROM canonical WHERE %s
		), observations AS (
			SELECT *,
				LAG(virtual_time_ns) OVER endpoint_order AS previous_time,
				LAG(value) OVER endpoint_order AS previous_value,
				LAG(offered) OVER endpoint_order AS previous_offered
			FROM available
			WINDOW endpoint_order AS (
				PARTITION BY endpoint_id, endpoint_lifetime ORDER BY virtual_time_ns, sample_seq
			)
		), intervals AS (
			SELECT *, value - previous_value AS delta, offered - previous_offered AS offered_delta
			FROM observations WHERE virtual_time_ns >= $5
		), eligible AS (
			SELECT virtual_time_ns, %s AS value, %s AS offered
			FROM intervals WHERE %s
		), diagnostics AS (
			SELECT
				(SELECT count(*) FROM available WHERE virtual_time_ns >= $5) AS source_count,
				count(*) AS interval_count,
				count(*) FILTER (WHERE offered > 0) AS offered_count
			FROM eligible
		), per_time AS (
			SELECT virtual_time_ns, SUM(value) AS value_sum,
				SUM(offered) AS offered_sum, count(*)::numeric AS sample_count
			FROM eligible GROUP BY virtual_time_ns
		), bounds AS (
			SELECT count(*) AS time_count, MIN(virtual_time_ns) AS first_time,
				MAX(virtual_time_ns) AS last_time FROM per_time
		), bucketed AS (
			SELECT per_time.*,
				CASE WHEN bounds.time_count <= $7 THEN virtual_time_ns::numeric
				ELSE FLOOR(
					(virtual_time_ns::numeric - first_time::numeric) * $7::numeric /
					(last_time::numeric - first_time::numeric + 1)
				) END AS bucket
			FROM per_time CROSS JOIN bounds
		), points AS (
			SELECT MAX(virtual_time_ns) AS virtual_time_ns,
				%s AS value, SUM(sample_count) AS sample_count
			FROM bucketed GROUP BY bucket HAVING %s
			ORDER BY MAX(virtual_time_ns) LIMIT $7
		)
		SELECT diagnostics.source_count, diagnostics.interval_count, diagnostics.offered_count,
			points.virtual_time_ns, points.value::text, points.sample_count::text
		FROM diagnostics LEFT JOIN points ON true ORDER BY points.virtual_time_ns`,
		column, offered, canonical, available, value, offeredValue, eligible, pointValue, having)
}

func percentileQuerySQL(duration, completion string) string {
	return fmt.Sprintf(`
		SELECT count(*)::text, AVG(%[1]s)::text, MIN(%[1]s)::text, MAX(%[1]s)::text,
			(percentile_disc(0.95) WITHIN GROUP (ORDER BY %[1]s))::text,
			(percentile_disc(0.99) WITHIN GROUP (ORDER BY %[1]s))::text
		FROM transfer_measurements
		WHERE run_db_id = $1 AND %[1]s IS NOT NULL AND %[2]s IS NOT NULL
			AND ($2 = '' OR backend_id = $2)
			AND ($3 = '' OR client_group_id = $3)
			AND ($4 = '' OR client_id = $4)
			AND %[2]s >= $5 AND ($6::bigint = 0 OR %[2]s < $6)`, duration, completion)
}
