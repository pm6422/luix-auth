import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { SignInPage } from "./pages/sign-in-page";
import { AccessDeniedPage, ErrorPage } from "./pages/status-pages";

function RootRedirect() {
  const location = useLocation();
  return <Navigate to={`/sign-in${location.search}`} replace />;
}

export function ExperienceApp() {
  return (
    <Routes>
      <Route path="/" element={<RootRedirect />} />
      <Route path="/sign-in" element={<SignInPage />} />
      <Route path="/access-denied" element={<AccessDeniedPage />} />
      <Route path="/error" element={<ErrorPage />} />
      <Route path="*" element={<RootRedirect />} />
    </Routes>
  );
}
