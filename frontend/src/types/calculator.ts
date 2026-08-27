/** Operations supported by the calculator's API */
export type Operation =
  | "add"
  | "subtract"
  | "multiply"
  | "divide"
  | "power"
  | "sqrt"
  | "percentage";

/** Request payload sent to POST /api/calculate */
export interface CalculateRequest {
  operation: Operation;
  a: number;
  b?: number;
}

/** Successful response payload from POST /api/calculate */
export interface CalculateResponse {
  result: number;
}

/** Error response from API */
export interface ApiErrorResponse {
  error: string;
}

/**
 * Result of using the calculator hook
 */
export interface UseCalculatorResult {
  operation: Operation;
  aInput: string;
  bInput: string;
  result: number | null;
  error: string | null;
  isLoading: boolean;
  isUnary: boolean;
  setOperation: (operation: Operation) => void;
  setAInput: (value: string) => void;
  setBInput: (value: string) => void;
  calculate: () => void;
}

/**
 * Props for the OperationSelector component
 */
export interface OperationSelectorProps {
  operation: Operation;
  onChange: (operation: Operation) => void;
}

/**
 * Props for the OperandInputs component
 */
export interface OperandInputsProps {
  aInput: string;
  bInput: string;
  isUnary: boolean;
  onChangeA: (value: string) => void;
  onChangeB: (value: string) => void;
}

/**
 * Props for the ResultDisplay component
 */
export interface ResultDisplayProps {
  result: number | null;
}

/**
 * Props for the ErrorMessage component
 */
export interface ErrorMessageProps {
  message: string | null;
}

/**
 * Props for the CalculatorView component
 */
export interface CalculatorViewProps {
  operation: Operation;
  aInput: string;
  bInput: string;
  result: number | null;
  error: string | null;
  isLoading: boolean;
  isUnary: boolean;
  onOperationChange: (operation: Operation) => void;
  onAChange: (value: string) => void;
  onBChange: (value: string) => void;
  onSubmit: () => void;
}
