---
id: feat-broken-checkout-ui
status: ready-for-dev
profile: standard
---

# Broken Checkout UI

## Screen Items & Actions

| Item | DataRef | Constraints | Action |
| :--- | :--- | :--- | :--- |
| Amount | Order.missing_field | Required | Display |
| Coupon | - | | Input |

## UI States

| State | Display / Behavior |
| :--- | :--- |
| Normal | Shows checkout form |
| Empty | Shows empty cart |
| Loading | Shows spinner |
