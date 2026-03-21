export type User = {
  id: string;
  name: string;
  email: string;
  created_at: Date;
  updated_at: Date;
};

interface UserWithPassword extends User {
  password: string;
}

export type RegisterRequest = Pick<
  UserWithPassword,
  "name" | "email" | "password"
>;

export type LoginRequest = Pick<UserWithPassword, "email" | "password">;
