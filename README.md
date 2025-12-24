# Rebalanceo de Portafolio – Ejercicio Técnico

Este repositorio contiene un módulo simple de rebalanceo de portafolio implementado en Go.

El objetivo es determinar qué acciones deben comprarse o venderse para alcanzar
una asignación objetivo, dado el portafolio actual y los precios de las acciones.

---

## Descripción del Problema

Modelamos un portafolio que:

- Contiene una colección de acciones con sus cantidades actuales
- Tiene una asignación objetivo definida como porcentajes por acción
- Utiliza los últimos precios disponibles para cada acción

Con esta información, el sistema calcula qué acciones deben **comprarse**,
**venderse** o **mantenerse** para rebalancear el portafolio.

---

## Decisiones de Diseño y Supuestos

Para mantener la solución enfocada y fácil de entender, se hicieron los siguientes supuestos:

- Se permiten fracciones de acciones
- No hay comisiones ni impuestos
- No hay posición explícita de efectivo (portafolio totalmente invertido)
- El rebalanceo se calcula en un solo paso usando precios actuales
- Las asignaciones objetivo deben sumar 100%

Estas simplificaciones permiten expresar la lógica de rebalanceo de forma clara.
En un sistema de producción, se deberían considerar comisiones, manejo de efectivo,
reglas de redondeo y ejecución parcial.

---

## Algoritmo de Rebalanceo

1. Calcular el valor total actual del portafolio
2. Calcular el valor objetivo para cada acción según su porcentaje de asignación
3. Comparar el valor actual vs el objetivo
4. Traducir la diferencia en acciones de COMPRA / VENTA / MANTENER

El rebalanceo se realiza en **espacio de valor**, no en espacio de cantidad, ya que
las asignaciones se definen como porcentajes del valor total del portafolio.

---

## Estructura del Proyecto
```
portfolio-management-module/
├── README.md
├── go.mod
├── src/
│   ├── models.go
│   ├── rebalance.go
│   └── rebalance_test.go
```

## Ejecutar los tests

```bash
go test ./src -v
```

---

## Casos de Test

| Test | Descripción |
|------|-------------|
| `TestRebalance_BasicScenario` | Escenario básico de rebalanceo (compra y venta) |
| `TestRebalance_InvalidAllocations` | Asignaciones que suman más de 100% |
| `TestRebalance_EmptyPortfolio` | Portafolio vacío (sin posiciones) |
| `TestRebalance_AlreadyBalanced` | Portafolio ya balanceado (sin cambios) |
| `TestRebalance_SingleStock` | Una sola acción al 100% |
| `TestRebalance_MissingPriceForPosition` | Precio faltante para posición existente |
| `TestRebalance_MissingPriceForAllocation` | Precio faltante para asignación objetivo |
| `TestRebalance_NewStockInAllocation` | Nueva acción en asignación (no en posiciones actuales) |
| `TestRebalance_AllocationSumLessThanOne` | Asignaciones que suman menos de 100% |
| `TestRebalance_SmallQuantities` | Cantidades muy pequeñas (prueba de precisión) |
| `TestRebalance_LargePortfolio` | Portafolio grande (5 acciones) + conservación de valor |
| `TestRebalance_ZeroPrice` | Acción con precio cero |
| `TestRebalance_NegativeAllocation` | Asignación negativa (documenta comportamiento actual) |
