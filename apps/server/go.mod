module github.com/mikekenway/strata/apps/server

go 1.25.1

require (
	github.com/mikekenway/strata/packages/logging v0.0.0
)

replace github.com/mikekenway/strata/packages/logging => ../../packages/logging
