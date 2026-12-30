# Silo, bridge or pool?

Four things they trade against each other

|                      | SILO                          | BRIDGE                 | POOL                  |
| :------------------- | :---------------------------- | :--------------------- | :-------------------- |
| **Isolation**        | the data lives somewhere else | a schema apart         | one WHERE from a leak |
| **Cost per tenant**  | a database each, even idle    | in between             | a few rows            |
| **Noisy neighbours** | can't happen                  | share the server       | share everything      |
| **Operations**       | a migration per tenant        | a migration per tenant | one of everything     |
