import django.db.models.deletion
from django.db import migrations, models


class Migration(migrations.Migration):

    initial = True

    dependencies = [
    ]

    operations = [
        migrations.CreateModel(
            name='Profession',
            fields=[
                ('id', models.BigAutoField(auto_created=True, primary_key=True, serialize=False, verbose_name='ID')),
                ('title', models.CharField(max_length=120)),
                ('description', models.TextField(blank=True)),
            ],
        ),
        migrations.CreateModel(
            name='Skill',
            fields=[
                ('id', models.BigAutoField(auto_created=True, primary_key=True, serialize=False, verbose_name='ID')),
                ('title', models.CharField(max_length=120, unique=True)),
            ],
        ),
        migrations.CreateModel(
            name='Warrior',
            fields=[
                ('id', models.BigAutoField(auto_created=True, primary_key=True, serialize=False, verbose_name='ID')),
                ('name', models.CharField(max_length=120)),
                ('race', models.CharField(max_length=20)),
                ('level', models.PositiveIntegerField(default=0)),
                ('profession', models.ForeignKey(blank=True, null=True, on_delete=django.db.models.deletion.SET_NULL, related_name='warriors', to='warriors.profession')),
            ],
        ),
        migrations.CreateModel(
            name='WarriorSkill',
            fields=[
                ('id', models.BigAutoField(auto_created=True, primary_key=True, serialize=False, verbose_name='ID')),
                ('level', models.PositiveIntegerField()),
                ('skill', models.ForeignKey(on_delete=django.db.models.deletion.CASCADE, related_name='warrior_skills', to='warriors.skill')),
                ('warrior', models.ForeignKey(on_delete=django.db.models.deletion.CASCADE, related_name='warrior_skills', to='warriors.warrior')),
            ],
        ),
        migrations.AddField(
            model_name='warrior',
            name='skills',
            field=models.ManyToManyField(related_name='warriors', through='warriors.WarriorSkill', to='warriors.skill'),
        ),
        migrations.AddConstraint(
            model_name='warriorskill',
            constraint=models.UniqueConstraint(fields=('warrior', 'skill'), name='unique_warrior_skill'),
        ),
    ]
