/** Health status values allowed by the contract (Health.yaml). */
export type HealthStatus = 'ok';

export interface Health {
  status: HealthStatus;
}
