import "./App.css";
import { CalculatorContainer } from "./components/Calculator/CalculatorContainer";

/**
 * Main application component
 * @returns Main application layout with calculator
 */
function App() {
  return (
    <div className="app">
      <CalculatorContainer />
    </div>
  );
}

export default App;
