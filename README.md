# Go Kalman Filter Trading Strategy

> **Note**: This is a spike/proof-of-concept project demonstrating Go development capabilities through a practical cryptocurrency trading application. It showcases clean code organization, proper testing, API integration, and implementation of simple mathematical concepts in Go.

A Go implementation of a statistical arbitrage trading strategy using Kalman filters and Kelly criterion position sizing for cryptocurrency pairs trading. This strategy identifies and trades on mean-reverting relationships between pairs of cryptocurrencies using advanced statistical techniques.

## Features

- **Kalman Filtering**: 
  - 1D mode: Estimates dynamic β coefficient for pairs trading
  - 2D mode: Estimates both α and β coefficients for more complex relationships
- **Position Sizing**: Kelly criterion with configurable risk parameters for optimal bet sizing
- **Market Integration**: Direct Coinbase API access with proper rate limiting and error handling
- **Analysis Tools**: Built-in backtesting with comprehensive performance metrics
- **Flexible Trading**: Support for minute, hour, and daily timeframes
- **Efficient Processing**: Optimized historical data retrieval with chunking

## Requirements

- Go 1.25.3 or higher
- Coinbase API credentials ([How to get credentials](https://docs.cdp.coinbase.com/api-reference/derivatives-api/rest-api/authentication))
- YAML configuration file (template provided)

## Quick Start

1. Clone and install:
```bash
git clone https://github.com/erx-in/kalman-pairs-trader.git
cd kalman-pairs-trader
go mod download
```

2. Set up configuration:
```bash
cp config.template.yaml config.local.yaml
# Edit config.local.yaml with your Coinbase API credentials
```

## Configuration

The strategy requires two configuration parts:

1. **API Configuration** (config.local.yaml):
```yaml
host: api.coinbase.com
max_samples: 350  # Maximum data points per API request
auth:
  key_name: your-api-key-name
  key_secret: |
    -----BEGIN EC PRIVATE KEY-----
    Your-Private-Key-Here
    -----END EC PRIVATE KEY-----
```

2. **Strategy Parameters** (command line flags):

Essential Parameters:
- `-base`: Trading pair to buy/sell (e.g., ETH-USD)
- `-hedge`: Correlated pair for hedging (e.g., BTC-USD)
- `-start`: Start time (RFC3339 format or Unix timestamp)
- `-end`: End time (RFC3339 format or Unix timestamp)
- `-gran`: Timeframe (ONE_MINUTE, ONE_HOUR, ONE_DAY)
- `-mode`: Filter type (K1D: β only, K2D: α and β)

Risk Management:
- `-kellyfraccap`: Maximum fraction of Kelly bet (0.0-1.0, default: 0.2)
- `-maxposition`: Maximum position size (0.0-1.0, default: 1.0)
- `-entryz`: Entry threshold in std. devs (default: 2.0)
- `-exitz`: Exit threshold in std. devs (default: 0.5)
- `-stopz`: Stop-loss threshold in std. devs (default: 4.0)

Filter Tuning:
- `-q`: Process noise, higher = faster adaptation (default: 1e-5)
- `-r`: Measurement noise, higher = smoother estimates (default: 1e-3)
- `-initalpha`: Initial α estimate for K2D mode (default: 1.0)
- `-initbeta`: Initial β estimate (default: 1.0)
- `-initvar`: Initial uncertainty in estimates (default: 1.0)

## Usage Example

Run a backtest on ETH-USD/BTC-USD with 2D Kalman filter:

```bash
go run ./apps/cli/main.go \
  -base ETH-USD \
  -hedge BTC-USD \
  -start "2024-04-01T00:00:00Z" \
  -end "2024-04-02T00:00:00Z" \
  -gran ONE_HOUR \
  -mode K2D \
  -kellyfraccap 0.1 \
  -maxposition 0.5
```

Example output:
```
Backtest Results
=======================
PnL:           0.0324
Sharpe Ratio:  1.2847
Max Drawdown:  0.0156
α coefficient: 0.0012
β coefficient: 0.9847
```

## Strategy Details

The strategy works in three steps:

1. **Relationship Estimation** (Kalman Filter)
   - K1D Mode: Estimates spread = price₁ - β·price₂
   - K2D Mode: Estimates spread = price₁ - (α + β·price₂)
   - Coefficients update dynamically as market conditions change

2. **Signal Generation**
   - Calculates z-score of spread: z = (spread - mean) / stddev
   - High z-score indicates overvaluation
   - Low z-score indicates undervaluation
   - Uses Welford's online algorithm for rolling statistics

3. **Position Management**
   - Opens positions when |z| > entryZ
   - Closes positions when |z| < exitZ
   - Forces exit when |z| > stopZ (stop-loss)
   - Sizes positions using Kelly criterion, capped for safety

### Example Trades

Long Base/Short Hedge when z < -entryZ:
- ETH-USD is undervalued relative to BTC-USD
- Buy ETH-USD, Sell BTC-USD
- Profit when relationship reverts to mean

Short Base/Long Hedge when z > entryZ:
- ETH-USD is overvalued relative to BTC-USD
- Sell ETH-USD, Buy BTC-USD
- Profit when relationship reverts to mean

### Model Limitations

As this is a proof-of-concept, the model makes several simplifying assumptions and omits important real-world factors:

- **Trading Costs**: No modeling of transaction fees, which can significantly impact profitability
- **Market Impact**: Assumes perfect execution without price slippage or liquidity constraints
- **Spread Costs**: Bid-ask spreads are not considered in the price modeling
- **Market Microstructure**: Order book dynamics and market maker behavior are not modeled
- **Risk Factors**: External events, news impact, and market regime changes are not considered

These limitations mean that actual trading performance would likely differ significantly from backtested results. This implementation focuses on demonstrating Go programming concepts rather than creating a production-ready trading system.

## Project Structure

- `/apps/cli`: Command-line interface and main entry point
- `/internal/coinbase`: Coinbase API client and authentication
- `/internal/config`: Configuration parsing and validation
- `/internal/marketdata`: Data structures and processing
- `/internal/strategy`: Core trading strategy implementation
  - kalman1d.go: 1D Kalman filter
  - kalman2d.go: 2D Kalman filter
  - kelly.go: Position sizing
  - pairs_strategy.go: Main strategy logic
  - spread.go: Spread calculations
  - welford.go: Online statistics

## Technical Demonstration

This project demonstrates several key aspects of Go development:

1. **Clean Architecture**
   - Proper package organization with clear separation of concerns
   - Internal packages for implementation details
   - Clear interfaces between components

2. **Go Best Practices**
   - Idiomatic Go code structure
   - Comprehensive test coverage
   - Error handling patterns
   - Configuration management
   - CLI application design

3. **Advanced Go Features**
   - Concurrent data processing
   - Interface implementations
   - Custom type definitions
   - Testing with table-driven tests
   - Go modules for dependency management

4. **Integration Skills**
   - REST API client implementation
   - Authentication handling
   - Rate limiting and backoff strategies
   - JSON/YAML parsing
   - External service integration

## License

MIT License

Copyright (c) 2025

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE. 

