# Rating Handlers

## Overview
gRPC handlers that implement the RatingService interface for ticket rating analytics.

## RatingHandler

### Methods

#### AggregatedScoresOverPeriod
- **Purpose**: Returns category scores with daily/weekly breakdown
- **Input**: Period (start_date, end_date)
- **Output**: Map of category names to aggregated results
- **Note**: Uses weekly aggregation for periods > 720 hours

#### OverallQualityScore
- **Purpose**: Returns overall quality score as percentage (0-100)
- **Input**: Period (start_date, end_date)  
- **Output**: Single percentage score
- **Note**: Average of all category scores in period

#### PeriodOverPeriodScoreChange
- **Purpose**: Compares current vs previous period scores
- **Input**: Period (start_date, end_date)
- **Output**: Difference in percentage points
- **Note**: Positive = improvement, negative = decline

#### ScoresByTicket
- **Purpose**: Returns category scores grouped by ticket ID
- **Input**: Period (start_date, end_date)
- **Output**: Map of ticket IDs to category scores
- **Note**: Useful for ticket-level analysis

## Usage
All handlers validate period requests and delegate to endpoint functions for business logic.