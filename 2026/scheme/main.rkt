#lang racket
(require "problem01.rkt")
(require "problem02.rkt")

(match (vector->list (current-command-line-arguments))
  [(list "1a") (printf "1a: ~a\n" (problem01a))]
  [(list "1b") (printf "1b: ~a\n" (problem01b))]
  [(list "2a") (printf "2a: ~a\n" (problem02a))]
  [(list "2b") (printf "2b: ~a\n" (problem02b))]
  [_ (displayln "Usage: racket main.rkt 1a,1b,2a,...12a,12b" (current-error-port))])
