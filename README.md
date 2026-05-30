# Amadeus Chess Engine

**Amadeus** là một chess engine được viết bằng **Golang**.

Đây là side project mình làm để thử nghiệm và học hỏi cách xây dựng một chess engine từ đầu. Mục tiêu chính của dự án không phải là tạo ra một engine thật mạnh ngay từ đầu, mà là hiểu rõ các phần quan trọng như biểu diễn bàn cờ, sinh nước đi, đánh giá vị trí, thuật toán search, perft testing và giao tiếp qua UCI.

Hiện tại engine vẫn đang trong giai đoạn thử nghiệm, nên có thể còn bug hoặc đôi khi đi những nước khá ngu.

## Tính năng hiện tại

- Biểu diễn bàn cờ và trạng thái ván cờ
- Sinh nước đi hợp lệ
- Perft tool để kiểm tra move generation
- Hàm đánh giá vị trí cơ bản
- Search cơ bản
- UCI mode thử nghiệm để chạy với các GUI như Cute Chess

## Quickstart

### Build và chạy perft tool

```bash
go run ./cmd/perft
```

### Chạy UCI session thử nghiệm

```bash
go run ./cmd/uci
```

Một số lệnh UCI cơ bản có thể thử:

```txt
uci
isready
position startpos
go depth 4
quit
```

### Chạy tests

```bash
go test ./...
```

## Project layout

```txt
cmd/
├── perft/        # Tool dùng để kiểm tra move generation
└── uci/          # Entrypoint chạy engine ở chế độ UCI

internal/
├── board/        # Board representation và move generation
├── eval/         # Evaluation routines
└── search/       # Search algorithms: negamax, random tests, ...
```

## Build binary

Build engine UCI thành file thực thi:

```bash
# Linux
make bin/uci

# Windows
make bin/uci.exe
```

Chạy engine:

```bash
# Linux
./bin/uci

# Windows
bin/uci.exe
```

## Chạy với Cute Chess

Có thể thêm Amadeus vào Cute Chess bằng cách build binary trước. 

Sau đó trong Cute Chess, thêm engine mới và trỏ command tới file `uci`.

Nếu chỉ muốn test nhanh, cũng có thể dùng:

```bash
go run ./cmd/uci
```

Tuy nhiên khi benchmark hoặc cho engine đấu nhiều ván, nên dùng binary đã build để ổn định và nhanh hơn.

## Mục tiêu học tập

Một số thứ mình muốn tìm hiểu và cải thiện dần trong Amadeus:

- Move generation chính xác
- Perft testing để debug luật cờ
- Evaluation function
- Negamax search
- Alpha-beta pruning
- Move ordering
- Quiescence search
- Iterative deepening
- Time management
- Transposition table
- UCI protocol
- Benchmark engine bằng Cute Chess

## Trạng thái dự án

Amadeus hiện vẫn là một engine thử nghiệm. Dự án có thể thay đổi liên tục khi mình học thêm và thử các ý tưởng mới.

Nếu engine chưa mạnh, search còn chậm, evaluation chưa tốt hoặc UCI còn thiếu tính năng thì đó cũng là một phần của quá trình phát triển.

## Ghi chú phát triển

Một vài việc nên làm thường xuyên khi phát triển engine:

```bash
go test ./...
```

Ngoài ra nên:

- Test perft với các vị trí chuẩn
- So sánh kết quả perft với engine khác như Stockfish
- Chạy nhiều ván bằng Cute Chess để phát hiện crash hoặc timeout
- Benchmark sau mỗi thay đổi lớn trong search hoặc evaluation
