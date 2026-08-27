import type { ErrorMessageProps } from "../../types/calculator";

/**
 * Error message component, renders an error message (validation or API error) if there is one
 * @param message - The error message to display (null if no error)
 * @returns Error message component
 */
export function ErrorMessage({ message }: ErrorMessageProps) {
  if (!message) {
    return null;
  }

  return (
    <div className="error-message" role="alert">
      {message}
    </div>
  );
}
