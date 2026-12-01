#lang racket
(provide problem01a problem01b)

(define (read_id_counts)
  (define lines (file->lines "../01.prod.txt"))
  (define numbers (map string->number lines))
  (define id_counts (make-hash))
  (for ([id numbers])
    (hash-update! id_counts id add1 0))

  id_counts)

(define (problem01a)
  (define id_counts (read_id_counts))
  (define ids
    (list->vector
      (sort (hash-keys id_counts)
            >
            #:key
            (lambda (id) (hash-ref id_counts id)))))

  (for/product ([x (in-vector (vector-take ids 3))]) x))

(define (problem01b)
  (define id_counts (read_id_counts))
  (define ids
    (list->vector
      (sort (hash-keys id_counts)
            <
            #:key
            (lambda (id) (hash-ref id_counts id)))))

  (for/product ([x (in-vector (vector-take ids 3))]) x))

