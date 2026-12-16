---
id: feat-broken-checkout
status: ready-for-dev
profile: standard
---

# Broken Checkout

## Behavior
```gherkin
Feature: Checkout
  Scenario: Only one happy scenario
    Given cart has items
    When user clicks pay
    Then order succeeds
```

## State Transitions

| State | Pay |
| :--- | :--- |
| Open | - |
