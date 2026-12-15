import type { Biodata, MatrimonyPhoto } from '../community/Biodata';

export type Details = Biodata & {
  region?: string; religion?: string; community?: string; sub_community?: string; caste_no_bar?: boolean; mother_tongue?: string; diet?: string; height_cm?: number;
  marital_status?: string; education_level?: string; occupation_category?: string; income_band?: string; family_type?: string;
};

export type Horoscope = {
  guna: number; max: number; kootas: { name: string; score: number; max: number }[]; doshas: string[]; exceptions: string[];
  their_moon: string; your_moon: string; their_mangal: 'yes' | 'no' | 'unknown'; your_mangal: 'yes' | 'no' | 'unknown';
  number_relation: string; their_root_number: number; their_root_graha: string; your_root_number: number; your_root_graha: string;
  viewer_is_groom_side: boolean;
  /** An approximate birth time: only Moon-based tables are read. */
  moon_only?: boolean; porutham_good?: number; porutham_total?: number; rajju?: 'good' | 'bad' | 'medium'; vedha?: 'good' | 'bad' | 'medium';
};

export type Candidate = {
  id: string; handle: string; details: Details; avatar: string; accent: string; age: number; photos: MatrimonyPhoto[];
  shared_interests: string[]; verified: boolean; phone_verified?: boolean; photos_blurred?: boolean; saved: '' | 'saved' | 'skipped'; interest: '' | 'sent' | 'received' | 'accepted' | 'declined' | 'expired';
  horoscope: Horoscope | null; horoscope_note?: string; reasons: string[];
};

export type DiscoverResponse = { items: Candidate[]; total: number; page: number; pages: number; horoscope_enabled?: boolean; needs_profile?: boolean };

export type Interest = {
  id: string; handle: string; display_name: string; avatar: string; accent: string; outgoing: boolean;
  status: 'pending' | 'accepted' | 'declined' | 'expired'; note: string; created_at: string; expires_at?: string; last_message?: string; unread?: number; responded_at?: string; feedback?: 'going_well' | 'talking' | 'not_right' | null;
};

export type Pick = Candidate & { source: 'compatibility' | 'beyond_horoscope' | 'family' };
export type PicksResponse = { items: Pick[]; day: string; next_at: string; horoscope_enabled?: boolean; needs_profile?: boolean };
export type Like = Candidate & { note: string; expires_at: string };
export type LikesResponse = { items: Like[]; horoscope_enabled?: boolean; needs_profile?: boolean };

export const REPORT_REASONS: [string, string][] = [
  ['scam', 'Asking for money or a scam'], ['impersonation', "Pretending to be someone else / using someone's photos"],
  ['intimate_images', 'Sharing or threatening to share intimate or morphed images'], ['harassment', 'Harassment, abuse or threats'],
  ['underage', 'Looks under 21'], ['married', 'Already married'], ['fake', 'Fake or misleading details'], ['other', 'Something else'],
];

export type MyProfile = {
  active: boolean; details: Details; hidden: boolean; horoscope_visible: boolean; verified: boolean;
  saved_search: Record<string, string>; photo_visibility?: 'all' | 'liked' | 'matched'; contact_rules?: { verified_only?: boolean; horoscope_only?: boolean }; verification: null | 'pending' | 'approved' | 'rejected'; has_birth_place: boolean; email_alerts: boolean;
};

export const displayName = (c: { handle: string; details?: Details; display_name?: string }) => c.details?.display_name || c.display_name || '@' + c.handle;
