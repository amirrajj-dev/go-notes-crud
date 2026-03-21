import { Navigate, Route, Routes } from "react-router";
import Home from "./pages/home/Home";
import Signup from "./pages/signup/Signup";
import SignIn from "./pages/signin/SignIn";
import { useGetMe } from "./hooks/queries/user";
import type { User } from "./types/user.type";
import { motion } from "framer-motion";

const App = () => {
  const { data, isLoading } = useGetMe();
  const currentUser = data?.data as User;
  if (isLoading) {
    return (
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        className="flex items-center justify-center min-h-screen bg-base-200"
      >
        <div className="flex flex-col items-center space-y-3">
          <span className="loading loading-spinner loading-lg text-success"></span>
          <p className="text-success text-lg font-medium">Checking session...</p>
        </div>
      </motion.div>
    );
  }

  return (
    <Routes>
      <Route path="/" element={currentUser ? <Home /> : <Navigate to="/signup" />} />
      <Route path="/signup" element={currentUser ? <Navigate to="/" /> : <Signup />} />
      <Route path="/signin" element={currentUser ? <Navigate to="/" /> : <SignIn />} />
    </Routes>
  );
};

export default App;
