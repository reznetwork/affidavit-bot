import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import DashboardLayout from "./components/DashboardLayout";
import PublicVerification from "./pages/PublicVerification";
import Chats from "./pages/Chats";
import ApiKeys from "./pages/ApiKeys";
import Verification from "./pages/Verification";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/verify" element={<PublicVerification />} />
        <Route path="/" element={<DashboardLayout />}>
          <Route index element={<Navigate to="/chats" replace />} />
          <Route path="chats" element={<Chats />} />
          <Route path="api-keys" element={<ApiKeys />} />
          <Route path="verification" element={<Verification />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
