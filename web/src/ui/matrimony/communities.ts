// Communities members can pick for their biodata, Karnataka first. The value
// stored is the label itself (free text on the server), so "Other" entries
// and older profiles keep working. Self-declared, optional, and shown only
// with the member's community-details consent. Sub-castes, sects and gotra go
// in the separate sub-community field.

export type CommunityGroup = { region: string; items: string[] };

export const COMMUNITIES: CommunityGroup[] = [
  { region: 'Karnataka: Vokkaliga', items: ['Vokkaliga', 'Vokkaliga – Gowda', 'Vokkaliga – Kunchitiga', 'Vokkaliga – Marasu', 'Vokkaliga – Hallikar', 'Vokkaliga – Nonaba', 'Vokkaliga – Reddy', 'Vokkaliga – Halakki', 'Vokkaliga – Sarpa', 'Vokkaliga – Tigala'] },
  { region: 'Karnataka: Lingayat / Veerashaiva', items: ['Lingayat', 'Lingayat – Panchamasali', 'Lingayat – Banajiga', 'Lingayat – Sadar', 'Lingayat – Jangama', 'Lingayat – Ganiga', 'Lingayat – Nonaba', 'Lingayat – Kudu Vokkaliga', 'Lingayat – Reddy', 'Lingayat – Hadapada', 'Lingayat – Shilavanta', 'Lingayat – Gowda'] },
  { region: 'Karnataka: Brahmin', items: ['Brahmin – Smartha', 'Brahmin – Madhwa', 'Brahmin – Sri Vaishnava (Iyengar)', 'Brahmin – Havyaka', 'Brahmin – Shivalli', 'Brahmin – Kota', 'Brahmin – Sthanika', 'Brahmin – Hoysala Karnataka', 'Brahmin – Babburkamme', 'Brahmin – Badaganadu', 'Brahmin – Mulukanadu', 'Brahmin – Deshastha', 'Brahmin – Chitpavan', 'Brahmin – Karhade', 'Brahmin – Gowda Saraswat (GSB)', 'Brahmin – Chitrapur Saraswat', 'Brahmin – Daivajna', 'Brahmin – Kandavara', 'Brahmin – Koteshwara'] },
  { region: 'Karnataka: other communities', items: ['Kuruba', 'Kuruba – Hande', 'Bunt (Nadava)', 'Billava', 'Mogaveera', 'Devadiga', 'Kodava', 'Arya Vysya', 'Vaishya – Nagarta', 'Devanga', 'Kumbara', 'Vishwakarma', 'Uppara', 'Golla / Yadava', 'Bestha / Gangamata', 'Ediga / Idiga', 'Naik / Valmiki / Beda', 'Madiga', 'Holeya / Adi Karnataka', 'Adi Dravida', 'Lambani / Banjara', 'Bhovi / Vaddar', 'Korama / Korcha', 'Tigala', 'Ganiga', 'Gaanigaru (oil)', 'Maratha', 'Rajput', 'Kshatriya', 'Namadhari Naik', 'Kotegar', 'Gudigar', 'Kunbi', 'Siddi', 'Kammara', 'Agasa / Madivala', 'Savita Samaj (Nayinda)', 'Kshatriya – Somavamsha Sahasrarjuna', 'Kurubar Gowda', 'Jogi', 'Kalal', 'Kurni', 'Sadaru', 'Thogata Veera', 'Padmashali', 'Swakula Sali', 'Patta Saali', 'Bhavasara Kshatriya', 'Gujjar', 'Marwari', 'Sindhi', 'Jain – Digambara', 'Jain – Shwetambara', 'Bunt Jain'] },
  { region: 'Karnataka: Muslim and Christian', items: ['Muslim – Sunni', 'Muslim – Shia', 'Muslim – Navayath', 'Muslim – Beary', 'Muslim – Dakhni', 'Muslim – Labbai', 'Christian – Mangalorean Catholic', 'Christian – Roman Catholic', 'Christian – Protestant (CSI)', 'Christian – Syrian'] },
  { region: 'Elsewhere in India', items: ['Brahmin – Iyer', 'Brahmin – Iyengar', 'Brahmin – Niyogi', 'Brahmin – Vaidiki', 'Brahmin – Nambudiri', 'Brahmin – Saraswat', 'Brahmin – Gaur', 'Brahmin – Kanyakubja', 'Brahmin – Maithil', 'Brahmin – Bengali', 'Nair', 'Ezhava / Thiyya', 'Syrian Christian', 'Chettiar', 'Mudaliar', 'Pillai', 'Vanniyar', 'Thevar / Mukkulathor', 'Gounder', 'Nadar', 'Naidu', 'Reddy', 'Kamma', 'Kapu', 'Velama', 'Raju', 'Yadav', 'Maratha', 'Kunbi', 'Agarwal', 'Baniya', 'Jat', 'Rajput', 'Kayastha', 'Khatri', 'Arora', 'Sikh – Jat', 'Sikh – Khatri', 'Patel / Patidar', 'Lohana', 'Brahmin – Nagar', 'Ahom', 'Odia – Karan', 'Scheduled Caste', 'Scheduled Tribe', 'OBC'] },
];

export const ALL_COMMUNITIES = COMMUNITIES.flatMap(g => g.items);
