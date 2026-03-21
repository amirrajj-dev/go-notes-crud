export type ApiResponse<T = any> = {
  success: boolean;
  message: string;
  data?: T;
  error?: string;
  timestamp: string;
  path: string;
}

export type ErrorResponse = {
  error: string;
  timestamp: string;
  path: string;
  success : boolean;
}