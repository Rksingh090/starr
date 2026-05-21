export type UserRole = "admin" | "trainer" | "participant";

export interface User {
  id: string;
  name: string;
  email: string;
  phone?: string;
  is_active: boolean;
  roles: UserRole[];
  created_at: string;
  updated_at: string;
}

export interface Training {
  id: string;
  title: string;
  description?: string;
  category: string;
  price: number;
  status: "draft" | "active" | "completed";
  start_date: string;
  end_date: string;
  trainer_id?: string;
  created_at: string;
  updated_at: string;
  sessions?: TrainingSession[];
  trainer_name?: string;
}

export interface TrainingSession {
  id: string;
  training_id: string;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
  meet_link?: string;
  created_at: string;
  updated_at: string;
}

export interface Enrollment {
  id: string;
  user_id: string;
  training_id: string;
  status: "pending" | "enrolled" | "completed";
  payment_status: "pending" | "paid" | "refunded";
  price_paid: number;
  coupon_id?: string;
  created_at: string;
  updated_at: string;
  training?: Training;
}

export interface AttendanceLog {
  id: string;
  enrollment_id: string;
  session_id: string;
  attended_at: string;
  status: "present" | "absent";
}

export interface FeedbackForm {
  id: string;
  training_id: string;
  questions: FeedbackQuestion[];
  created_at: string;
}

export interface FeedbackQuestion {
  id: string;
  text: string;
  type: "text" | "rating" | "multiple_choice";
  options?: string[];
}

export interface FeedbackResponse {
  id: string;
  feedback_form_id: string;
  user_id: string;
  enrollment_id: string;
  answers: Record<string, string | number>;
  submitted_at: string;
}

export interface Assessment {
  id: string;
  training_id: string;
  title: string;
  questions: AssessmentQuestion[];
  passing_score: number;
  created_at: string;
}

export interface AssessmentQuestion {
  id: string;
  question_text: string;
  options: string[];
  correct_index: number;
}

export interface AssessmentSubmission {
  id: string;
  assessment_id: string;
  user_id: string;
  enrollment_id: string;
  answers: Record<string, number>;
  score: number;
  status: "passed" | "failed";
  submitted_at: string;
}

export interface StoredFile {
  file_id: string;
  original_filename: string;
  file_size: number;
  content_type: string;
  created_at: string;
}

export interface Certificate {
  id: string;
  certificate_code: string;
  enrollment_id: string;
  user_id: string;
  training_id: string;
  file_id: string;
  issued_at: string;
  training_title?: string;
  recipient_name?: string;
  download_url?: string;
}

export interface Recording {
  id: string;
  training_id: string;
  session_id: string;
  title: string;
  file_id: string;
  duration: number; // in seconds
  created_at: string;
}

export interface PlaybackLog {
  id: string;
  user_id: string;
  recording_id: string;
  progress_seconds: number;
  duration_seconds: number;
  updated_at: string;
}

export interface Resource {
  id: string;
  training_id: string;
  title: string;
  file_id: string;
  access_level: "public" | "enrolled" | "admin";
  created_at: string;
}

export interface Coupon {
  id: string;
  code: string;
  discount_type: "fixed" | "percent";
  discount_value: number;
  expiry_date: string;
  usage_limit: number;
  times_used: number;
  created_at: string;
}

export interface Payment {
  id: string;
  enrollment_id: string;
  order_id: string;
  payment_id?: string;
  amount: number;
  status: "pending" | "captured" | "failed";
  created_at: string;
}

export interface Notification {
  id: string;
  user_id: string;
  title: string;
  message: string;
  channel: "email" | "sms" | "in-app";
  status: "pending" | "sent" | "failed" | "read";
  created_at: string;
}
