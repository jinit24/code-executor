# Billing

Should be an interesting problem. Why and how would people pay for this?

## Required steps

Figure out:

1. How to price and see if other existing platforms have api access.
2. How to actually code? Like how to keep a track of variables and will definitely need DB then.
3. Payment gateway and stuff. Making it secure and preferably outsource to not lose anybody's money.

## Model-1

### Cost

1. 25 Rs per day, 300 for 15 day and 500 for a month.
2. Give the TPS limit, time limit. Specify rules: no creating new files or internet access. Languages support java, python.

### How to Keep track

1. Create a psql db(another docker container) and have table with billing info. schema - id, expire_date, amount_paid,
   num_subscribed
2. Will need to figure out how to persist storage in azure.
3. Stripe seems like an easy option for integration and money collection.
4. Will need to keep track of number of requests.