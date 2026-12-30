# babalu_tfidf

Go library for ranking keywords across documents using TF-IDF, with configurable tokenization and stop-word filtering.

## Run the example

From the repository root, run the following commands with Go 1.18 or later.

~~~sh
cd example
go run .
~~~

Each line in the synthetic sample is a separate document. The example prints terms with their average weights, then their total weights.

## Privacy

CalculateTermFrequencies prints the terms it extracts. Avoid feeding it private text when sharing terminal output or logs. Use synthetic data for public examples.
