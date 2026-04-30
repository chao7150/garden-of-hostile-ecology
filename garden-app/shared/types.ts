export interface AttackEvent {
  source_ip: string;
  protocol: string;
  source_port: number;
  payload_size: number;
  timestamp: string;
}

export type GridData = number[];