# Rating Aggregation Jobs

## Overview
Background jobs that pre-calculate rating aggregations for improved query performance.

## JobAggregateRatingsByPeriod

### Purpose
Aggregates daily ratings by category to improve API response times.

### Process
1. **Find Latest Date**: Gets last aggregation date or earliest rating date
2. **Load Categories**: Fetches rating categories with weights
3. **Group Ratings**: Groups ratings by date and category
4. **Calculate Scores**: Applies weighted scoring algorithm
5. **Batch Insert**: Saves aggregated results to database

### Scoring Algorithm
```
Category Score = (Sum of Weighted Ratings) / (Count × Max Rating × Weight)
```

## GetCategoryPercentage

### Purpose
Calculates percentage score for a category based on weighted ratings.

### Parameters
- `ratings`: List of ratings for the category
- `categoryWeight`: Weight of the category (0.0-1.0)
- `cfg`: Configuration with max rating value

### Returns
Percentage score (0.0-1.0) representing category performance.

## Helper Functions

### getRatingCategoryMap
- **Purpose**: Creates map of category ID to weight
- **Returns**: `map[int64]float64`

### getLatestAggregateDate  
- **Purpose**: Finds latest aggregation date or earliest rating date
- **Returns**: `*time.Time` or nil if no data

## Configuration
- `RATING_SCALE_MAX_VALUE`: Maximum rating value (default: 5.0)
- Batch size: 100 records per database insert