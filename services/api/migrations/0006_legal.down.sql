drop policy if exists consents_self_write on consents;
alter table consents drop column if exists method, drop column if exists witness,
  drop column if exists representative, drop column if exists given_by;
drop table if exists legal_acceptances;
drop table if exists legal_documents;
