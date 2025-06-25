# Math Skills

This project calculates basic statistics (Average, Median, Variance, Standard Deviation) from a list of numbers provided in a file.

## How to Run

1. Make sure you have [Go installed](https://golang.org/dl/).
2. Place your data in a text file (e.g., `data.txt`), with one integer per line:

```
189
113
121
114
145
110
```

3. Run the program:

```
go run main.go data.txt

or 

go run . data.txt
```

## Output Format

The program prints the following statistics, rounded to the nearest integer:

```
Average: <value>
Median: <value>
Variance: <value>
Standard Deviation: <value>
```

## Example

Given `data.txt`:

```
10
20
30
40
50
```

The output will be:

```
Average: 30
Median: 30
Variance: 200
Standard Deviation: 14
```

## Testing

You can test the program with any file containing integers, one per line. The output will match the format above. 

## Done by :
- Maryam Ali Hasan