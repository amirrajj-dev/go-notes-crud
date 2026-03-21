import { useState } from "react";
import { motion } from "framer-motion";
import { useRegister } from "../../hooks/mutations/register";
import { Mail, Lock, User as UserIcon, Eye, EyeOff } from "lucide-react";
import { Link, useNavigate } from "react-router";
import { toast } from "sonner";
import type { RegisterRequest } from "../../types/user.type";

const Signup = () => {
  const { mutate, isPending } = useRegister();
  const navigate = useNavigate();
  const [form, setForm] = useState<RegisterRequest>({
    name: "",
    email: "",
    password: "",
  });
  const [isShowPassword, setIsShowPassword] = useState<boolean>(false);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setForm((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!form.name.trim() || !form.email.trim() || !form.password.trim()) {
      toast.info("please fill all the fields");
      return;
    }
    mutate(form, {
      onSuccess: () => {
        navigate("/")
      },
    });
  };

  return (
    <div className="flex items-center justify-center min-h-screen bg-base-200 px-4">
      <motion.div
        initial={{ opacity: 0, y: 30 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, ease: "easeOut" }}
        className="w-full max-w-md p-8 rounded-lg shadow-lg bg-base-100 border border-base-300"
      >
        <motion.h2
          initial={{ opacity: 0, y: -10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
          className="text-2xl md:text-3xl font-bold text-center text-success mb-6"
        >
          Create an Account
        </motion.h2>

        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Name */}
          <div className="form-control">
            <label className="label">
              <span className="text-base text-success font-medium mb-0.5">
                Full Name
              </span>
            </label>
            <div className="relative">
              <UserIcon
                className="absolute left-3 top-1/2 -translate-y-1/2 z-50 text-base-content/70"
                size={18}
              />
              <input
                type="text"
                name="name"
                placeholder="John Doe"
                value={form.name}
                onChange={handleChange}
                className="input outline-none input-success w-full pl-10"
              />
            </div>
          </div>

          {/* Email */}
          <div className="form-control">
            <label className="label">
              <span className="text-base text-success font-medium mb-0.5">
                Email
              </span>
            </label>
            <div className="relative">
              <Mail
                className="absolute left-3 top-1/2 -translate-y-1/2 z-50 text-base-content/70"
                size={18}
              />
              <input
                type="email"
                name="email"
                placeholder="you@example.com"
                value={form.email}
                onChange={handleChange}
                className="input outline-none input-success w-full pl-10"
              />
            </div>
          </div>

          {/* Password */}
          <div className="form-control">
            <label className="label">
              <span className="text-base text-success font-medium mb-0.5">
                Password
              </span>
            </label>
            <div className="relative">
              <Lock
                className="absolute left-3 top-1/2 -translate-y-1/2 z-50 text-base-content/70"
                size={18}
              />
              {isShowPassword ? (
                <EyeOff
                onClick={()=>setIsShowPassword(false)}
                  className="absolute right-3 top-1/2 -translate-y-1/2 z-50 text-base-content/70"
                  size={18}
                />
              ) : (
                <Eye
                onClick={()=>setIsShowPassword(true)}
                  className="absolute right-3 top-1/2 -translate-y-1/2 z-50 text-base-content/70"
                  size={18}
                />
              )}
              <input
                type={isShowPassword ? "text" : "password"}
                name="password"
                placeholder="********"
                value={form.password}
                onChange={handleChange}
                className="input outline-none input-success w-full pl-10 placeholder:translate-y-0.5"
              />
            </div>
          </div>

          <motion.button
            type="submit"
            whileTap={{ scale: 0.96 }}
            disabled={isPending}
            className="btn btn-success btn-soft w-full mt-6"
          >
            {isPending ? (
              <span className="loading loading-spinner"></span>
            ) : (
              "Sign Up"
            )}
          </motion.button>
        </form>

        <motion.p
          className="text-sm text-center mt-4 text-base-content/80"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.6 }}
        >
          Already have an account?{" "}
          <Link
            to="/signin"
            className="text-success font-medium hover:underline"
          >
            Sign in
          </Link>
        </motion.p>
      </motion.div>
    </div>
  );
};

export default Signup;
