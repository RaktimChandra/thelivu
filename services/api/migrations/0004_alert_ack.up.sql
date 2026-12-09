-- 0004 Safety alerts can be acknowledged with a short note of what was done.
alter table alerts add column ack_note text check (char_length(ack_note) <= 300);
