%dw 2.0
input rows application/csv
output application/apex
---
rows map (row) -> {
    FirstName: row.given,
    LastName: row.family,
    Email: if (isEmpty(row.email)) null else row.email
} as Object {class: "Contact"}
