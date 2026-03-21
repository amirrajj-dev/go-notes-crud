import { axiosInstance } from "../libs/axios";
import type { ApiResponse } from "../types/api.type";
import type { CreateNoteRequest, Note, UpdateNoteRequest } from "../types/note.type";
import type { LoginRequest, RegisterRequest, User } from "../types/user.type";

const notesApi = {
  createNote: (data: CreateNoteRequest) =>
    axiosInstance.post<ApiResponse<Note>>("/notes", data).then((res) => res.data),
  getAllNotes: () => axiosInstance.get<ApiResponse<Note[]>>("/notes").then((res) => res.data),
  getNote: (noteId: string) =>
    axiosInstance.get<ApiResponse<Note>>(`/notes/${noteId}`).then((res) => res.data),
  deleteNote: (noteId: string) =>
    axiosInstance.delete<ApiResponse>(`/notes/${noteId}`).then((res) => res.data),
  updateNote: (noteId: string, data: UpdateNoteRequest) =>
    axiosInstance.put<ApiResponse<Note>>(`/notes/${noteId}`, data).then((res) => res.data),
};

const usersApi = {
  register: (data: RegisterRequest) =>
    axiosInstance.post<ApiResponse<User>>("/auth/register", data).then((res) => res.data),
  login: (data: LoginRequest) =>
    axiosInstance.post<ApiResponse<User>>("/auth/login", data).then((res) => res.data),
  getMe: () => axiosInstance.get<ApiResponse<User>>("/auth/me").then((res) => res.data),
};

export const api = {
  ...notesApi,
  ...usersApi,
};
