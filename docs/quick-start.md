
# Getting Started

## Dependencies

`kubectl` - v1.23+

`helm` - v3.8+ due to support for OCI registries

## Install

1. Apply manifests for COSI API and Controller
```
kubectl apply -k github.com/kubernetes-sigs/container-object-storage-interface-api
kubectl apply -k github.com/kubernetes-sigs/container-object-storage-interface-controller
```

2. Generate a [values.yaml](../helm/cosi-driver/values.yaml) to reflect your Hyperstore configuration. NOTE: Only provide the admin credentials if you require the KEY authentication type (not recommended) - see [Grant Bucket Access](#grant-bucket-access)

3. Install the chart from this repository using the values.yaml you just created:
```
helm install cloudian-cosi-driver ./helm/cosi-driver -f values.yaml
```

The chart in this repository uses its release namespace for the service
account, credentials, and leader-election permissions. The sidecar runs without
debug logging and shares its socket through group 65532; custom driver images
must provide `/bin/sh` and `/entrypoint.sh`.

## Create a Bucket

### Create a BucketClass

Create a yaml file containing your preferred bucket class configuration, e.g. `bucketclass.yaml`:
```
apiVersion: objectstorage.k8s.io/v1alpha1
kind: BucketClass
metadata:
  name: cloudian-bucketclass
driverName: cloudian-cosi-driver
deletionPolicy: Delete
```

Apply the BucketClass Resource:
```
kubectl apply -f bucketclass.yaml
```

### Create a BucketClaim

Create a yaml file with your preferred bucket claim configuration, e.g. `bucketclaim.yaml`:
```
apiVersion: objectstorage.k8s.io/v1alpha1
kind: BucketClaim
metadata:
  name: cloudian-bucketclaim
spec:
  bucketClassName: cloudian-bucketclass
  protocols:
    - S3
```
Apply the BucketClaim Resource:
```
kubectl apply -f bucketclaim.yaml
```

A `bucket` kubernetes resource object will then be created as well as an actual bucket in the HyperStore backend.

### Bucket Configuration Parameters

Set these optional string parameters on the BucketClass:

| Parameter | Values |
| --- | --- |
| `storagePolicyID` | HyperStore storage policy ID |
| `versioning` | `Enabled` or `Suspended` |
| `objectLockEnabled` | `"true"` or `"false"` |
| `retentionMode` | `GOVERNANCE` or `COMPLIANCE` |
| `retentionDays`, `retentionYears` | Positive integer; specify exactly one with `retentionMode` |
| `lifecyclePolicy` | JSON S3 lifecycle configuration with a nonempty `Rules` array |

Retention requires `objectLockEnabled: "true"`, which also enables versioning.
Object Lock cannot be reversed. Retention protects object versions but does not
delete them after expiry; lifecycle rules schedule cleanup separately. For
versioned buckets, configure noncurrent-version expiration and delete-marker
cleanup as appropriate. Retained objects and legal holds can prevent bucket
deletion.

For example:

```yaml
parameters:
  objectLockEnabled: "true"
  retentionMode: "COMPLIANCE"
  retentionDays: "30"
  lifecyclePolicy: |
    {"Rules":[
      {"Status":"Enabled","Filter":{"Prefix":""},"Expiration":{"Days":30},
       "NoncurrentVersionExpiration":{"NoncurrentDays":1}},
      {"Status":"Enabled","Filter":{"Prefix":""},
       "Expiration":{"ExpiredObjectDeleteMarker":true}}
    ]}
```

Each lifecycle rule must have a status, a filter, and at least one action.
The lifecycle policy replaces the existing rule set. Parameters are applied
when a bucket is provisioned, not continuously or to imported buckets. If
configuration fails after bucket creation, a retry reapplies the requested
settings. The driver does not compare the existing bucket's parameters before
reapplying them. Invalid parameters return gRPC `InvalidArgument`, and an S3
`BucketAlreadyExists` error returns `AlreadyExists`. The driver needs the
corresponding S3 versioning, Object Lock, and lifecycle permissions.

## Delete a Bucket

To delete a bucket, simply remove the corresponding BucketClaim, e.g:
```
kubectl delete bucketclaim cloudian-bucketclaim
```
This will delete the `bucket` kubernetes resource object. Whether the actual bucket in HyperStore is deleted depends
on the `deletionPolicy` set in the BucketClass.
The driver does not empty buckets or bypass retention. Already-missing buckets
are treated as deleted, allowing cleanup to be retried.

## Grant Bucket Access

### Create a BucketAccessClass

Create a yaml file containing your preferred bucket access class configuration, e.g. `bucketaccessclass.yaml`:
```
apiVersion: objectstorage.k8s.io/v1alpha1
kind: BucketAccessClass
metadata:
  name: cloudian-bucketaccessclass                                  
driverName: cloudian-cosi-driver           
authenticationType: IAM
```
The `authenticationType` can be set to either IAM (recommended) or KEY. IAM will grant access to buckets via IAM users. KEY will grant access via Cloudian users and requires the admin credentials to be provided to do so.

Optional `BucketAccessClass.parameters` select permissions using
`objectDataAccessMode`, `objectMetadataAccessMode`, and
`bucketMetadataAccessMode`. Each accepts `ReadOnly`, `WriteOnly`, `ReadWrite`,
or `Any` (no permissions for that category). If none is specified, the
original object-data read/write policy is used. If any is specified, omitted
categories grant no permissions and at least one category must grant access.
Bucket-tag writes and deletes use the `s3:PutBucketTagging` permission.

When an IAM user already exists during a grant retry, the driver deletes its
existing access keys before issuing a replacement. Existing credentials for
that user will stop working.

Apply the BucketAccessClass Resource:
```
kubectl apply -f bucketaccessclass.yaml
```

### Create a BucketAccess

Create a yaml file with your preferred bucket access configuration, e.g. `bucketaccess.yaml`:
```
apiVersion: objectstorage.k8s.io/v1alpha1
kind: BucketAccess
metadata:
  name: cloudian-bucketaccess
spec:
  bucketClaimName: cloudian-bucketclaim
  bucketAccessClassName: cloudian-bucketaccessclass
  credentialsSecretName: cloudian-secret
  serviceAccountName: cloudian-serviceaccount
```
Apply the BucketAccess Resource:
```
kubectl apply -f bucketaccess.yaml
```

Then depending on the `authenticationType` specified in the BucketAccessClass, access the bucket will be granted by
either IAM or keys and the credentials will be stored in a secret with the name specified in the BucketAccess.

## Revoke Bucket Access

To revoke access to a bucket, simply remove the corresponding BucketAccess, e.g:
```
kubectl delete bucketclaim cloudian-bucketclaim
```
This will delete the secret containing the credentials to access the bucket, and ensure that those credentials are
no longer valid.
