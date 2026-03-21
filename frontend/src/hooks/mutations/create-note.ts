import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { CreateNoteRequest, Note } from "../../types/note.type";
import { api } from "../../api/api.helper";
import type { ApiResponse, ErrorResponse } from "../../types/api.type";
import { toast } from "sonner";
import type { AxiosError } from "axios";

export const useCreateNote = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateNoteRequest) => api.createNote(data),
    onMutate: async (data: CreateNoteRequest) => {
      await queryClient.cancelQueries({ queryKey: ["notes"] });
      const previousNotes = queryClient.getQueryData<ApiResponse<Note[]>>([
        "notes",
      ]);
      if (!data.title || !data.content) {
        throw new Error("Missing required fields");
      }
      const tempId = `temp-id-${Date.now()}`;
      const tempUserId = `temp-user-id-${Date.now()}`;
      const tempNote: Note = {
        id: tempId,
        title: data.title,
        content: data.content,
        pinned: data.pinned,
        user_id: tempUserId,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };

      queryClient.setQueryData<ApiResponse<Note[]>>(["notes"], (old) => {
        if (!old?.data) {
          return {
            success: true,
            message: "notes fetched succesfully",
            data: [tempNote],
            timestamp: new Date().toISOString(),
            path: "/api/notes",
          };
        }
        return {
          ...old,
          data: [tempNote, ...old.data],
        };
      });

      return {
        previousNotes,
        tempId,
      };
    },
    onSuccess: (response, _variables, context) => {
        toast.success(`Note "${response.data?.title}" created successfully`);
        queryClient.setQueryData<ApiResponse<Note[]>>(["notes"], (old) => {
          if (!old?.data) {
            return {
              success: true,
              message: "Notes fetched successfully",
              data: response.data ? [response.data] : [],
              timestamp: response.timestamp,
              path: response.path,
            };
          }
          return {
            ...old,
            data: old.data.map((p) =>
              p.id === context?.tempId ? response.data! : p,
            ),
          };
        });
        queryClient.invalidateQueries({queryKey : ["notes"]})
    },
    onError : (error: AxiosError , _variables , context)=>{
        const previousNotes = context?.previousNotes?.data
        queryClient.setQueryData(["notes"] , previousNotes)
        toast.error((error.response?.data as ErrorResponse).error || error.message || "failed to create note")
    },
    onSettled : ()=>{
        queryClient.invalidateQueries({queryKey : ["notes"]})
    }
  });
};
