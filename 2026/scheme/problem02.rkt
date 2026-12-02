#lang racket
(provide problem02a problem02b)

(define (read_program)
  (string-trim (file->string "../02.prod.txt")))

(define shifts (hash #\r 0 #\o 1 #\y 2 #\g 3 #\b 4 #\v 5))

(define (total-distance positions)
  (for/sum ([from (cons 0 positions)] [to positions])
    (define d (modulo (- to from) 6))
    (if (zero? d) 6 d)))

(define (problem02a)
  (total-distance
   (for/list ([c (in-string (read_program))]) (hash-ref shifts c))))

(define (problem02b)
  (define (rank c) (if (char=? c #\r) 6 (hash-ref shifts c)))
  (total-distance
   (for/list ([c (sort (string->list (read_program)) > #:key rank)])
     (hash-ref shifts c))))
