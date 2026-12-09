drop table if exists research_pseudonyms;
drop table if exists app_events;
alter table trials drop column if exists scored, drop column if exists n, drop column if exists n_correct;
