export type Note = {
  id: string;
  user_id: string;
  title: string;
  content: string;
  pinned: boolean;
  created_at: string;
  updated_at: string;
}


export type CreateNoteRequest = Pick<Note , "title" | "content" | "pinned">

export type UpdateNoteRequest = Partial<Pick<Note , "title" | "content" | "pinned">>